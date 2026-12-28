export interface FlatCaddyConfig {
  i?: number;
  type?: string;
  rewrite_uri?: string;
  rewrite_strip_path_prefix?: string;
  file_server?: string;
  reverse_proxy?: string;
  match_host?: string[];
  match_path?: string[];
  host?: string;
  // NEW interface
  spa_path?: string[];
  cors_origins?: string[]
}

interface CaddyMatch {
  host?: string[];
  path?: string[];
}

type CaddyHandler =
  | { handler: "rewrite"; uri?: string; strip_path_prefix?: string }
  | {
      handler: "reverse_proxy";
      upstreams: { dial: string }[];
      transport?: { protocol: string; tls: Record<string, never> };
      headers?: { request: { set: { Host: string[] } } };
    }
  | { handler: "file_server"; root: string }
  | { handler: "headers"; response: { deferred: boolean; delete: string[] } }
  | { handler: "subroute"; routes: any[] }

interface CaddyRoute {
  match?: CaddyMatch[];
  handle: CaddyHandler[];
}

export interface CaddyConfig {
  listen: string[];
  routes: CaddyRoute[];
}

// A "TLS reverse_proxy to a fixed host" handler is the signature of the
// S3-backed FE pattern (as opposed to a plain dial-based reverse_proxy).
function extractS3Host(route: CaddyRoute): string | undefined {
  const handler = route.handle?.find(
    (h): h is Extract<CaddyHandler, { handler: "reverse_proxy" }> =>
      h.handler === "reverse_proxy" && !!h.transport?.tls
  );
  if (!handler) return undefined;
  return handler.headers?.request?.set?.Host?.[0] ?? handler.upstreams?.[0]?.dial;
}

function mapSingleRoute(route: CaddyRoute): FlatCaddyConfig {
  const result: FlatCaddyConfig = {};

  for (const handler of route.handle ?? []) {
    if (handler.handler === "rewrite") {
      if (handler.uri) result.rewrite_uri = handler.uri;
      if (handler.strip_path_prefix) result.rewrite_strip_path_prefix = handler.strip_path_prefix;
    } else if (handler.handler === "file_server") {
      result.file_server = handler.root;
    } else if (handler.handler === "reverse_proxy") {
      if (handler.transport?.tls) result.host = extractS3Host(route);
      else result.reverse_proxy = handler.upstreams?.[0]?.dial;
    } else if (handler.handler === "subroute") {
      const origins = handler.routes?.[0]?.match?.[0]?.header?.Origin;
      if (origins) result.cors_origins = origins;
    }
  }

  const match = route.match?.[0];
  if (match?.host) result.match_host = match.host;
  if (match?.path) {
    // An S3 route with a rewrite is a page route, otherwise it serves assets
    if (result.host && result.rewrite_uri) result.spa_path = match.path;
    else result.match_path = match.path;
  }

  result.type = result.reverse_proxy ? "BE" : "FE";
  return result;
}

const sameList = (a: string[] = [], b: string[] = []) => JSON.stringify(a) === JSON.stringify(b);

export function transformCaddyConfig(config: CaddyConfig): FlatCaddyConfig[] {
  const rows = (config?.routes ?? []).map(mapSingleRoute);
  const used = new Set<number>();
  const assetsOf = new Map<number, string[]>();

  // Pair each page route with its asset route, even if they aren't adjacent
  rows.forEach((page, p) => {
    if (!page.host || !page.rewrite_uri) return;
    const dir = page.rewrite_uri.slice(0, page.rewrite_uri.lastIndexOf("/") + 1);

    const a = rows.findIndex(
      (row, idx) =>
        !used.has(idx) &&
        row.host === page.host &&
        !row.rewrite_uri &&
        !row.rewrite_strip_path_prefix &&
        sameList(row.match_host, page.match_host) &&
        !!row.match_path?.length &&
        row.match_path.every((path) => path.startsWith(dir))
    );

    if (a !== -1) {
      used.add(a);
      assetsOf.set(p, rows[a].match_path!);
    }
  });

  return rows
    .map((row, idx) => (assetsOf.has(idx) ? { ...row, match_path: assetsOf.get(idx) } : row))
    .filter((_, idx) => !used.has(idx))
    .map((row, i) => ({ ...row, i }));
}

function corsHandler(origins: string[]): CaddyHandler {
  const header = { Origin: origins };

  return {
    handler: "subroute",
    routes: [
      {
        match: [{ header }],
        handle: [
          {
            handler: "headers",
            response: {
              deferred: true,
              set: {
                "Access-Control-Allow-Origin": ["{http.request.header.Origin}"],
                "Access-Control-Allow-Methods": ["GET, POST, PUT, PATCH, DELETE, OPTIONS"],
                "Access-Control-Allow-Headers": ["{http.request.header.Access-Control-Request-Headers}"],
                "Access-Control-Allow-Credentials": ["true"],
              },
              add: { Vary: ["Origin"] },
            },
          },
        ],
      },
      {
        match: [{ method: ["OPTIONS"], header }],
        handle: [{ handler: "static_response", status_code: 204 }],
      },
    ],
  };
}

// Specific paths first, then host-only catch-alls, then global catch-alls
function rank(item: FlatCaddyConfig): number {
  if (item.cors_origins?.length && !item.host && !item.reverse_proxy && !item.file_server) return -1;
  if (item.match_path?.some((path) => path !== "/*")) return 0;
  return item.match_host?.length ? 1 : 2;
}

export function reverseTransformCaddyConfig(flatArray: FlatCaddyConfig[], listen: string[] = [":443"]): CaddyConfig {
  const rows = flatArray.flatMap((item): FlatCaddyConfig[] => {
    if (!item.host || !item.rewrite_uri) return [item];

    const page = { ...item, match_path: item.spa_path };
    if (!item.match_path?.length) return [page];

    const assets = { ...item, rewrite_uri: undefined, rewrite_strip_path_prefix: undefined };
    return [assets, page];
  });

  rows.sort((a, b) => rank(a) - rank(b));

  return {
    listen,
    routes: rows.map((item) => {
      // const handle: CaddyHandler[] = [];
      const handle: CaddyHandler[] = [
        {
          handler: "headers",
          response: { deferred: true, delete: ["Via", "Server", "X-Amz-*", "X-amz-*"] },
        },
      ];

      if (item.rewrite_uri || item.rewrite_strip_path_prefix) {
        handle.push({
          handler: "rewrite",
          ...(item.rewrite_uri ? { uri: item.rewrite_uri } : {}),
          ...(item.rewrite_strip_path_prefix ? { strip_path_prefix: item.rewrite_strip_path_prefix } : {}),
        });
      }
      if (item.cors_origins?.length) handle.push(corsHandler(item.cors_origins));
      if (item.reverse_proxy) {
        handle.push({ handler: "reverse_proxy", upstreams: [{ dial: item.reverse_proxy }] });
      }
      if (item.file_server) {
        handle.push({ handler: "file_server", root: item.file_server });
      }
      if (item.host) {
        handle.push({
          handler: "reverse_proxy",
          upstreams: [{ dial: `${item.host}:443` }],
          transport: { protocol: "http", tls: {} },
          headers: { request: { set: { Host: [item.host] } } },
        });
      }

      const route: CaddyRoute = { handle };
      if (item.match_host?.length || item.match_path?.length) {
        route.match = [
          {
            ...(item.match_host?.length ? { host: item.match_host } : {}),
            ...(item.match_path?.length ? { path: item.match_path } : {}),
          },
        ];
      }
      return route;
    }),
  };
}

// OLD CODE
// function hasRewrite(route: CaddyRoute): boolean {
//   return !!route.handle?.some((h) => h.handler === "rewrite");
// }

// function hasMatch(route: CaddyRoute): boolean {
//   return !!(route.match && route.match.length);
// }

// function mapSingleRoute(route: CaddyRoute, index: number): FlatCaddyConfig {
//   const result: FlatCaddyConfig = {
//     i: index,
//     rewrite_uri: undefined,
//     rewrite_strip_path_prefix: undefined,
//     file_server: undefined,
//     reverse_proxy: undefined,
//     match_host: undefined,
//     match_path: undefined,
//     host: undefined,
//   };

//   if (Array.isArray(route.handle)) {
//     for (const handler of route.handle) {
//       if (handler.handler === "rewrite") {
//         if (handler.uri) result.rewrite_uri = handler.uri;
//         if (handler.strip_path_prefix) result.rewrite_strip_path_prefix = handler.strip_path_prefix;
//       } else if (handler.handler === "file_server") {
//         result.file_server = handler.root;
//       } else if (handler.handler === "reverse_proxy") {
//         if (handler.transport?.tls) {
//           // S3-style TLS proxy - capture as `host`, not `reverse_proxy`
//           result.host = extractS3Host(route);
//         } else {
//           result.reverse_proxy = handler.upstreams?.[0]?.dial;
//         }
//       }
//     }
//   }

//   if (Array.isArray(route.match)) {
//     for (const matchRule of route.match) {
//       // BUG FIX: keep the full array - the old code did matchRule.host[0] /
//       // matchRule.path[0], silently dropping every entry after the first.
//       if (matchRule.host) result.match_host = matchRule.host;
//       if (matchRule.path) result.match_path = matchRule.path;
//     }
//   }

//   return result;
// }

// OLD CODE
// export function transformCaddyConfig(config: CaddyConfig): FlatCaddyConfig[] {
//   const result: FlatCaddyConfig[] = [];
//   const routes = config?.routes;

//   if (!routes) {
//     return result;
//   }

//   for (let idx = 0; idx < routes.length; idx++) {
//     const route = routes[idx];
//     const host = extractS3Host(route);

//     // Look for the exact pair reverseTransformCaddyConfig produces for an S3
//     // app: [match+reverse_proxy route] immediately followed by
//     // [rewrite+reverse_proxy route, host-only match (or no match, for
//     // backwards-compat with pre-fix configs)], both hitting the same host.
//     // Merge them back into ONE flat row instead of two.
//     if (host && hasMatch(route) && !hasRewrite(route)) {
//       const next = routes[idx + 1];
//       const nextHost = next ? extractS3Host(next) : undefined;

//       if (
//         next &&
//         nextHost === host &&
//         hasRewrite(next) &&
//         (!hasMatch(next) || (next.match?.length === 1 && next.match[0].host && !next.match[0].path))
//       ) {
//         const matchRule = route.match![0];
//         const rewriteHandler = next.handle.find(
//           (h): h is Extract<CaddyHandler, { handler: "rewrite" }> => h.handler === "rewrite"
//         );

//         result.push({
//           i: result.length,
//           host,
//           match_host: matchRule.host,
//           match_path: matchRule.path,
//           rewrite_uri: rewriteHandler?.uri,
//           rewrite_strip_path_prefix: rewriteHandler?.strip_path_prefix,
//           file_server: undefined,
//           reverse_proxy: undefined,
//         });

//         idx++; // consume the paired route too, don't emit it separately
//         continue;
//       }
//     }

//     result.push(mapSingleRoute(route, result.length));
//   }

//   return result;
// }

// OLD CODE
// export function reverseTransformCaddyConfig(flatArray: FlatCaddyConfig[], listen: string[] = [":443"]): CaddyConfig {
//   const arrayUsed: FlatCaddyConfig[] = flatArray.flatMap((item) => {
//     if (!item.host) return [item];

//     const rows: FlatCaddyConfig[] = [];

//     if (item.match_path?.length || item.match_host?.length) {
//       rows.push({ ...item, rewrite_uri: undefined, rewrite_strip_path_prefix: undefined });
//     }
//     if (item.rewrite_uri) {
//       // FIX: previously this also cleared `match_host`, which produced a
//       // route with NO match block at all - i.e. an unconditional catch-all
//       // that swallows every host's requests before later routes (other
//       // apps/domains) ever get evaluated. The fallback/rewrite route must
//       // still be scoped to this item's host; only `match_path` should be
//       // dropped here, since the rewrite should apply to every path under
//       // that host, not just the asset path(s) matched by the row above.
//       rows.push({ ...item, match_path: undefined });
//     }

//     // host set but neither match_* nor rewrite_uri given - don't silently drop it
//     return rows.length ? rows : [item];
//   });

//   return {
//     listen,
//     routes: arrayUsed.map((item: FlatCaddyConfig) => {
//       const handle: CaddyHandler[] = [];

//       // Rewrite handler - truthy checks, not `!== undefined`, so empty-string
//       // form defaults ("") don't produce a handler with junk fields.
//       if (item.rewrite_uri || item.rewrite_strip_path_prefix) {
//         handle.push({
//           handler: "rewrite",
//           ...(item.rewrite_uri ? { uri: item.rewrite_uri } : {}),
//           ...(item.rewrite_strip_path_prefix
//             ? { strip_path_prefix: item.rewrite_strip_path_prefix }
//             : {}),
//         });
//       }

//       // Plain reverse_proxy, e.g. a backend service dial address
//       if (item.reverse_proxy) {
//         handle.push({
//           handler: "reverse_proxy",
//           upstreams: [{ dial: item.reverse_proxy }],
//         });
//       }

//       // Static file server
//       if (item.file_server) {
//         handle.push({ handler: "file_server", root: item.file_server });
//       }

//       // S3-backed FE: proxy to the bucket over TLS, forcing the Host header
//       if (item.host) {
//         handle.push({
//           handler: "reverse_proxy",
//           upstreams: [{ dial: `${item.host}:443` }],
//           transport: { protocol: "http", tls: {} },
//           headers: { request: { set: { Host: [item.host] } } },
//         });
//       }

//       const route: CaddyRoute = { handle };

//       // host + path go into ONE match object (AND'd), not two separate
//       // objects (which Caddy treats as OR'd alternatives).
//       if (item.match_host?.length || item.match_path?.length) {
//         route.match = [
//           {
//             ...(item.match_host?.length ? { host: item.match_host } : {}),
//             ...(item.match_path?.length ? { path: item.match_path } : {}),
//           },
//         ];
//       }

//       return route;
//     })
//   };
// }
