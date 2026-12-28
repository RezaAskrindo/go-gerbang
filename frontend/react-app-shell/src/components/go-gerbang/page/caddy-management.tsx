import { useState, useEffect, lazy } from "react";
import { Plus, Send, Ban, Save, EllipsisVertical } from "lucide-react";
import useSWR from "swr";

import { zodResolver } from "@hookform/resolvers/zod"
import { useForm } from "react-hook-form"
import { z } from "zod"
import type { ColumnDef } from "@tanstack/react-table";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button";
import { ButtonGroup, ButtonGroupSeparator } from "@/components/ui/button-group"
import { Badge } from "@/components/ui/badge";
import { DragHandle } from "@/components/data-table";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Input } from "@/components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { SheetClose } from "@/components/ui/sheet";
import { Spinner } from "@/components/ui/spinner";

import SheetForm from "@/components/sheet-form";
import CardInformation from "@/components/card-information";

import { fetchSWR } from "@/services/use-swr-service";
import { BackendUrlBase, FetchCsrfToken } from "@/services/baseService";

import { cn } from "@/lib/utils";
import { ENV_STATUS } from "@/lib/constants";
import {
  reverseTransformCaddyConfig,
  transformCaddyConfig,
  type FlatCaddyConfig
} from "@/lib/caddy";

import { ComboboxMultipleCreatable } from "../combobox-multiple-creatable";

const CodeHighlighter = lazy(() => import("@/components/CodeHighlighter"));

const defaultForm: Record<string, Partial<FlatCaddyConfig>> = {
  s_three_object: {
    type: "FE",
    rewrite_uri: "/mfe/react-app-shell/index.html",
    match_path: [
      "/mfe/react-app-shell/assets/*",
      "/mfe/react-app-shell/vite.svg"
    ],
    host: "s3.nevaobjects.id"
  },
  frontend: {
    type: "FE",
    rewrite_uri: "/index.html",
    file_server: "/Users/reza/Documents/web/golang/go-gerbang/frontend/react-app-shell/dist"
  },
  backend: {
    type: "BE",
    match_path: ["/api/*"],
    rewrite_strip_path_prefix: "/api",
    reverse_proxy: "localhost:8000"
  }
}

function SheetFormChild({ openSheet, dataForm, setOpenSheet, setCaddyConfig }: {
  openSheet: boolean
  dataForm?: FlatCaddyConfig
  setOpenSheet?: (data: boolean) => void
  setCaddyConfig?: (data: FlatCaddyConfig) => void
}) {
  const formSchema = z.object({
    type: z.string(),
    // match_host: z.string().min(1, {message: "Match Host is required"}),
    match_host: z.array(z.string().min(1, {message: "Match Host is required"})),
    rewrite_uri: z.string().optional(),
    rewrite_strip_path_prefix: z.string().optional(),
    file_server: z.string().optional(),
    reverse_proxy: z.string().optional(),
    match_path: z.array(z.string()).optional(),
    spa_path: z.array(z.string()).optional(),
    cors_origins: z.array(z.string()).optional(),
    host: z.string().optional(),
    i: z.number().optional(),
  });

  const emptyValues = {
    type: "", match_host: [], match_path: [], spa_path: [], cors_origins: [], rewrite_uri: "",
    rewrite_strip_path_prefix: "", file_server: "", reverse_proxy: "", host: "",
  };

  const form = useForm<z.infer<typeof formSchema>>({
    resolver: zodResolver(formSchema),
    defaultValues: emptyValues,
  });

  const [type] = form.watch(["type"]);

  const getDefaultForm = (key: keyof typeof defaultForm) => {
    const values = defaultForm[key];
    if (!values) return;

    form.reset({
      ...values,
    });
  };

  async function onSubmit(values: z.infer<typeof formSchema>) {
    let cleanValue = Object.fromEntries(
      Object.entries(values).filter(([_, value]) => {
        if (Array.isArray(value)) {
          return value.length > 0;
        }
        if (typeof value === "string") {
          return value.trim() !== "";
        }
        return true;
      })
    );

    if (dataForm?.i !== undefined) {
      cleanValue = {
        ...cleanValue,
        i: dataForm.i
      }
    }

    setCaddyConfig?.(cleanValue as FlatCaddyConfig);
    setOpenSheet?.(false);
  }

  useEffect(() => {
    if (openSheet) form.reset({ ...emptyValues, ...dataForm });
  }, [dataForm, openSheet]);

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="flex flex-col h-full overflow-hidden">
        <div className="grid flex-1 auto-rows-min gap-6 px-4 overflow-auto pb-3">
          <div className="flex flex-row items-center justify-between">
            <div>Example:</div>
            <ButtonGroup>
              <Button variant="secondary" size="sm" type="button" onClick={() => getDefaultForm("s_three_object")}>S3 (FE)</Button>
              <ButtonGroupSeparator />
              <Button variant="secondary" size="sm" type="button" onClick={() => getDefaultForm("frontend")}>FE</Button>
              <ButtonGroupSeparator />
              <Button variant="secondary" size="sm" type="button" onClick={() => getDefaultForm("backend")}>BE</Button>
              <ButtonGroupSeparator />
            </ButtonGroup>
          </div>
          <FormField
            control={form.control}
            name="type"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Type Config{type}</FormLabel>
                <FormControl>
                    <Select name={field.name} value={field.value ?? ""} onValueChange={(v) => v && field.onChange(v)}>
                      <SelectTrigger id="module_type" className={cn(`w-full ${field.value && 'border-green-700'}`)}>
                        <SelectValue placeholder="Module Type" />
                      </SelectTrigger>
                      <SelectContent position="item-aligned">
                        <SelectItem value="FE">Frontend</SelectItem>
                        <SelectItem value="BE">Backend</SelectItem>
                      </SelectContent>
                    </Select>
                  </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name="match_host"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Match Host</FormLabel>
                <FormControl>
                  <ComboboxMultipleCreatable value={field.value} onValueChange={field.onChange} className={cn(field.value?.length && 'border-green-700 focus:border-green-700! focus:ring-green-700/40!')} placeholder="Match Host" />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh: example.com, subdomain.example.com</p>
              </FormItem>
            )}
          />
          {type !== "BE" && <FormField
            control={form.control}
            name="rewrite_uri"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Rewrite FE</FormLabel>
                <FormControl>
                  <Input type="text" placeholder="Rewrite FE" className={cn(field.value && 'border-green-700 focus:border-green-700! focus:ring-green-700/40!')} {...field} />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh SPA: /index.html</p>
                <p className="text-xs">Contoh S3: /path/index.html</p>
              </FormItem>
            )}
          />}
          {type !== "BE" && <FormField
            control={form.control}
            name="file_server"
            render={({ field }) => (
              <FormItem>
                <FormLabel>File Server</FormLabel>
                <FormControl>
                  <Input type="text" placeholder="File Server" className={cn(field.value && 'border-green-700 focus:border-green-700! focus:ring-green-700/40!')} {...field} />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh SPA: /home/web/spa</p>
              </FormItem>
            )}
          />}
          <FormField
            control={form.control}
            name="match_path"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Match Path</FormLabel>
                <FormControl>
                  <ComboboxMultipleCreatable value={field.value} onValueChange={field.onChange} className={cn(field.value?.length && 'border-green-700 focus:border-green-700! focus:ring-green-700/40!')} placeholder="Match Path" />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh Prefix: <strong>/api/*</strong> di proxy ke <strong>example.com/api/*</strong></p>
                <p className="text-xs">Contoh S3: <strong>/path/assets/*</strong> atau <strong>/path/favicon.ico</strong></p>
              </FormItem>
            )}
          />
          {type !== "BE" && <FormField
            control={form.control}
            name="spa_path"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Page Path (S3)</FormLabel>
                <FormControl>
                  <ComboboxMultipleCreatable value={field.value} onValueChange={field.onChange} placeholder="Page Path" />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh: /dashboard dan /dashboard/*. Kosongkan untuk semua path.</p>
              </FormItem>
            )}
          />}
          {type !== "FE" && <FormField
            control={form.control}
            name="rewrite_strip_path_prefix"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Rewrite Path Prefix</FormLabel>
                <FormControl>
                  <Input type="text" placeholder="Rewrite Path Prefix" className={cn(field.value && 'border-green-700 focus:border-green-700! focus:ring-green-700/40!')} {...field} />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh: <strong>/api</strong>, (tergantung pada match path di atas) maka proxy <strong>/api</strong> menjadi path <strong>localhost:9000/</strong></p>
              </FormItem>
            )}
          />}
          {type !== "FE" && <FormField
            control={form.control}
            name="reverse_proxy"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Reverse Proxy</FormLabel>
                <FormControl>
                  <Input type="text" placeholder="Reverse Proxy" className={cn(field.value && 'border-green-700 focus:border-green-700! focus:ring-green-700/40!')} {...field} />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh: localhost:9000 menjadi sumber proxy</p>
              </FormItem>
            )}
          />}
          {type !== "BE" && <FormField
            control={form.control}
            name="host"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Host</FormLabel>
                <FormControl>
                  <Input type="text" placeholder="Host" className={cn(field.value && 'border-green-700 focus:border-green-700! focus:ring-green-700/40!')} {...field} />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh: s3.example.com</p>
              </FormItem>
            )}
          />}
          <FormField
            control={form.control}
            name="cors_origins"
            render={({ field }) => (
              <FormItem>
                <FormLabel>Cors Origin</FormLabel>
                <FormControl>
                  <ComboboxMultipleCreatable value={field.value} onValueChange={field.onChange} className={cn(field.value?.length && 'border-green-700 focus:border-green-700! focus:ring-green-700/40!')} placeholder="Match Host" />
                </FormControl>
                <FormMessage />
                <p className="text-xs">Contoh: http://localhost:3000, https://localhost:3000</p>
              </FormItem>
            )}
          />
        </div>
        <div className="mt-auto flex flex-row w-full gap-2 p-4">
          <SheetClose asChild>
            <Button className="flex-1" variant="outline"><Ban /> Close</Button>
          </SheetClose>
          <Button className="flex-1" type="submit"><Save /> Save</Button>
        </div>
      </form>
    </Form>
  )
}

const contohCaddy = [
  {
    title: "1. FE utama dari S3 (path /)",
    note: "Page Path dikosongkan, sehingga semua path yang tidak dipakai entry lain akan membuka aplikasi ini.",
    code: `
Type Config  : Frontend
Match Host   : grc.siskor.web.id
Match Path   : /mfe/grc/assets/*, /mfe/grc/vite.svg
Page Path    : (kosong)
Rewrite FE   : /mfe/grc/index.html
Host         : s3.nevaobjects.id
`,
  },
  {
    title: "2. Micro frontend di sub path dari S3",
    note: "Vite base: /mfe/grc-dashboard/ dan router basename: /dashboard. Entry ini juga melayani remoteEntry.js untuk module federation.",
    code: `
Type Config  : Frontend
Match Host   : grc.siskor.web.id
Match Path   : /mfe/grc-dashboard/*
Page Path    : /dashboard, /dashboard/*
Rewrite FE   : /mfe/grc-dashboard/index.html
Host         : s3.nevaobjects.id
`,
  },
  {
    title: "3. File langsung dari S3 (tanpa rewrite)",
    note: "Path pada URL sama dengan path object di S3.",
    code: `
Type Config  : Frontend
Match Host   : grc.siskor.web.id
Match Path   : /doc, /doc/*
Host         : s3.nevaobjects.id
`,
  },
  {
    title: "4. SPA dari folder server (File Server)",
    note: "Buat DUA entry. Jika hanya satu, file JS dan CSS ikut di-rewrite menjadi index.html.",
    code: `
# Entry A (assets)
Type Config  : Frontend
Match Host   : app.example.com
Match Path   : /assets/*, /vite.svg
File Server  : /home/web/spa

# Entry B (halaman)
Type Config  : Frontend
Match Host   : app.example.com
Rewrite FE   : /index.html
File Server  : /home/web/spa
`,
  },
  {
    title: "5. Backend di sub path",
    note: "Request /backend/users diteruskan ke localhost:9000/users.",
    code: `
Type Config         : Backend
Match Host          : grc.siskor.web.id
Match Path          : /backend/*
Rewrite Path Prefix : /backend
Reverse Proxy       : localhost:9000
`,
  },
  {
    title: "6. Backend satu domain penuh",
    note: "Semua request pada domain ini diteruskan ke service.",
    code: `
Type Config   : Backend
Match Host    : gateway.siskor.web.id
Reverse Proxy : localhost:9000
`,
  },
  {
    title: "7. CORS untuk development",
    note: "Buat entry khusus, field lain dikosongkan. Berlaku untuk semua path pada host tersebut, termasuk backend. Hapus setelah selesai development.",
    code: `
Type Config  : Frontend
Match Host   : grc.siskor.web.id
CORS Origins : https://localhost:3000
`,
  },
];

function ContentCaddyGuide() {
  return (
    <div>
      <h2 className="font-bold mb-2">Petunjuk Untuk Caddy Management:</h2>
      <ol className="text-sm list-decimal flex flex-col gap-2 ms-5">
        <li>
          <span className="font-semibold underline">Type Config</span> berisikan jenis konfigurasi, yaitu Frontend atau Backend.
        </li>
        <li>
          <span className="font-semibold underline">Match Host</span> berisikan domain atau subdomain tanpa https://.
        </li>
        <li>
          <span className="font-semibold underline">CORS Origins</span> berisikan origin yang diizinkan, lengkap dengan http/https dan port, tanpa garis miring di akhir.
        </li>
        <li>
          <span className="font-semibold underline">Match Path</span> berisikan path file atau API. Kosongkan jika berlaku untuk semua path.
        </li>
        <li>
          <span className="font-semibold underline">Page Path</span> (khusus S3) berisikan path halaman, contoh /dashboard dan /dashboard/*.
        </li>
        <li>
          <span className="font-semibold underline">Rewrite FE</span> berisikan lokasi index.html. Untuk S3, Match Path assets harus berada di folder yang sama dengan index.html ini.
        </li>
        <li>
          <span className="font-semibold underline">File Server</span> berisikan full-path folder build di server.
        </li>
        <li>
          <span className="font-semibold underline">Rewrite Path Prefix</span> berisikan awalan path yang dibuang sebelum diteruskan ke backend.
        </li>
        <li>
          <span className="font-semibold underline">Reverse Proxy</span> berisikan alamat service backend, contoh localhost:9000.
        </li>
        <li>
          <span className="font-semibold underline">Host</span> berisikan host S3 tanpa https://, contoh s3.nevaobjects.id.
        </li>
      </ol>

      <h3 className="font-bold mt-4 mb-2">Contoh Pengisian:</h3>
      <div className="text-sm flex flex-col gap-4">
        {contohCaddy.map((item) => (
          <div key={item.title}>
            <p className="font-semibold">{item.title}</p>
            <p>{item.note}</p>
            <pre className="no-scrollbar min-w-0 overflow-x-auto">
              <CodeHighlighter lang="sh" code={item.code.trim()} />
            </pre>
          </div>
        ))}
      </div>

      <p className="text-sm mt-4">
        Urutan diatur otomatis: CORS, lalu path khusus, lalu host saja. Jika ada path yang saling tumpang tindih, letakkan yang lebih spesifik terlebih dahulu.
      </p>
    </div>
  );
}

export default function CaddyManagement() {
  const [openDialog, setOpenDialog] = useState(false);
  const [openSheet, setOpenSheet] = useState(false);

  const { data, isLoading, mutate } = useSWR(`${BackendUrlBase}/check-local-service?url=http://localhost:2019/config&getRes=true`, fetchSWR);

  const currectDataCaddy = transformCaddyConfig(data?.apps?.http?.servers?.srv0);
  const [caddyConfig, setCaddyConfig] = useState<FlatCaddyConfig>();

  const columnsDetailCaddy: ColumnDef<FlatCaddyConfig>[] = [
    {
      id: "drag",
      header: () => null,
      cell: ({ row }) => row.original?.i && row.original.i > -1 ? <DragHandle id={row.original.i} /> : null,
    },
    {
      accessorKey: "i",
      header: "Type",
      cell: ({ row }) => {
        const raw = row.original;
        let type = "FE";
        if (raw.rewrite_uri && raw.rewrite_strip_path_prefix) {
          type = "FE-BE";
        } else if (raw.rewrite_strip_path_prefix) {
          type = "BE";
        }

        return type;
      }
    },
    {
      accessorKey: "match_host",
      header: "Match Host",
    },
    {
      accessorKey: "spa_path",
      header: "SPA Path",
    },
    {
      accessorKey: "rewrite_uri",
      header: "Rewrite (FE)",
    },
    {
      accessorKey: "file_server",
      header: "File Server (FE)",
    },
    {
      accessorKey: "match_path",
      header: "Match Path (BE)",
    },
    {
      accessorKey: "rewrite_strip_path_prefix",
      header: "Rewrite (BE)",
    },
    {
      accessorKey: "reverse_proxy",
      header: "Reverse Proxy (BE)",
    },
    {
      accessorKey: "host",
      header: "Host (S3)",
    },
    {
      accessorKey: "cors_origins",
      header: "CORS",
    },
    {
      accessorKey: "id",
      header: () => null,
      cell: ({ row }) => {
        const raw = row.original;
        raw.type = "FE";
        if (raw.rewrite_uri && raw.rewrite_strip_path_prefix) {
          raw.type = "FE-BE";
        } else if (raw.rewrite_strip_path_prefix) {
          raw.type = "BE";
        }

        return (
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <Button variant="ghost" className="data-[state=open]:bg-muted text-muted-foreground flex size-6" size="icon">
                <EllipsisVertical />
                <span className="sr-only">Open menu</span>
              </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-32">
              <DropdownMenuItem onClick={() => {setOpenSheet(true);setCaddyConfig(raw);}}>Edit</DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem variant="destructive" onClick={() => {setCaddyConfig(raw);setOpenDialog(true)}}>Delete</DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        )
      }
    }
  ];

  const [reorderedData, setReorderedData] = useState<FlatCaddyConfig[] | null>(null);
  const handleDataReorder = (newOrderedData: FlatCaddyConfig[]) => {
    setReorderedData(newOrderedData)
  }

  const [applyState, setApplyState] = useState(false);

  const applyConfig = async () => {
    setApplyState(true);

    const PORT_CADDY = ENV_STATUS.MODE === "development" ? [":2001"] : [":443", ":80"];
    // FOR PROXY TO GATEWAY
    // const PORT_CADDY = [":443", ":80"];

    let getAllCaddyConfig = reorderedData ?? currectDataCaddy;

    if (caddyConfig) {
      if (caddyConfig?.i !== undefined) {
        if (Object.keys(caddyConfig).length > 1) {
          getAllCaddyConfig[caddyConfig?.i] = caddyConfig;
        } else {
          getAllCaddyConfig.splice(caddyConfig?.i, 1);
        }
      } else {
        getAllCaddyConfig.push(caddyConfig);
      }
    }

    const parseConfig = reverseTransformCaddyConfig(getAllCaddyConfig, PORT_CADDY);
    const listTlsHosts = parseConfig?.routes?.flatMap(el =>
      el.match?.flatMap(elem => elem?.host ?? [] ) ?? []
    );
    const uniqueHosts = [...new Set(listTlsHosts)];

    const appendixForm = ENV_STATUS.MODE === "development" ? {
      pki: { // FOR LOCALHOST DEV
        certificate_authorities: {
          local: {
            install_trust: false
          }
        }
      }
    } : {
      tls: { // FOR TLS PRODUCTION
        certificates: {
          automate: uniqueHosts
        }
      }
    };
    // FOR PROXY TO GATEWAY
    // const appendixForm ={
    //   tls: {
    //     certificates: {
    //       automate: uniqueHosts
    //     }
    //   }
    // };

    const oldDataCaddy = data?.apps?.http?.servers?.srv0 ?? {}

    const initialForm = {
      http: {
        servers: {
          srv0: {
            ...oldDataCaddy,
            ...parseConfig
          }
        }
      }
    }
    const payload = {
      apps: {
        ...initialForm,
        ...appendixForm
      }
    };

    // console.log(payload)

    try {
      const getCsrf = await FetchCsrfToken();

      const response = await fetch(`${BackendUrlBase}/proxy-local-service?url=http://localhost:2019/load`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json", "X-SGCsrf-Token": getCsrf },
        body: JSON.stringify(payload),
      });

      if (!response.ok) throw new Error(response.statusText || "Apply Config Failed");

      const data = await response.json();
      // console.log(data);

      mutate();
      setApplyState(false);
      setCaddyConfig(undefined);
      setReorderedData(null);
      toast.success(data?.message ?? "Apply Config Success");
    } catch (err) {
      setApplyState(false);
      // setCaddyConfig(undefined);
      console.error("Apply Config error:", err);
      const errorMessage = err instanceof Error ? err.message : "Unknown error";
      toast.error("Apply Config failed: " + errorMessage);
    }
  }

  return (
    <div className="flex-1 flex-col gap-8 md:flex">
      <div className="flex items-center justify-between gap-2">
        <div className="flex flex-col gap-1">
          <h2 className="text-2xl font-semibold tracking-tight">
            Caddy Management
          </h2>
          <p className="text-muted-foreground">
            Here&apos;s list Caddy Setup
          </p>
        </div>
        <div className="flex items-center gap-2">
          {caddyConfig || reorderedData ? <Button onClick={applyState ? () => console.log("") : applyConfig} variant="destructive" disabled={applyState}>
            {applyState ? <Spinner /> : <Send /> }
            {applyState ? "Loading..." : "Apply" }
            <Badge variant="secondary">1</Badge>
          </Button> : null}
          <Button onClick={() => {setOpenSheet(true);setCaddyConfig(undefined)}} variant="outline">
            <Plus />
            Setup
          </Button>
        </div>
      </div>
      <div className="grid grid-cols-1 gap-4">
        <div>
          {isLoading ? <p>Loading...</p> : <CardInformation
            name="Caddy Setup"
            description="There is list of Caddy for Domain"
            rowIdKey="i"
            data={reorderedData ?? currectDataCaddy}
            columnsDetail={columnsDetailCaddy}
            handleDataReorder={handleDataReorder}
          />}
        </div>
        <div>
          <CardInformation name="CADDY MANAGEMENT GUIDE" Content={ContentCaddyGuide} />
        </div>
      </div>
      <SheetForm  name="Caddy Form" openSheet={openSheet}  setOpenSheet={setOpenSheet} >
        <SheetFormChild
          openSheet={openSheet}
          dataForm={caddyConfig}
          setOpenSheet={setOpenSheet}
          setCaddyConfig={setCaddyConfig}
        />
      </SheetForm>
      <AlertDialog open={openDialog} onOpenChange={setOpenDialog}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete Setting Caddy?</AlertDialogTitle>
            <AlertDialogDescription>
              This action will delete the data. Data deleted cannot be restored.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <div className="overflow-auto">
            <pre>{JSON.stringify(caddyConfig, null, 2)}</pre>
          </div>
          <AlertDialogFooter>
            <AlertDialogAction>Cancel</AlertDialogAction>
            <AlertDialogCancel variant="destructive" onClick={() => {
              if (caddyConfig?.i !== undefined) {
                const { i } = caddyConfig;
                setCaddyConfig({ i });
              }
            }}>Delete</AlertDialogCancel>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
