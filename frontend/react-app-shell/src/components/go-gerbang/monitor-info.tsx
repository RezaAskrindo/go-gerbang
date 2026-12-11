
import { useEffect, useState, startTransition } from "react";
import useSWR from "swr";

import {
  Area,
  AreaChart,
  CartesianGrid,
  XAxis,
} from "recharts";

import {
  Card,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart";

import { BackendUrlBase } from "@/services/baseService";
import { SWRDashboardConfig } from "@/services/use-swr-service";

// ------------------------------------
// Configuration
// ------------------------------------

const MAX_POINTS = 100;

const chartConfig = {
  value: {
    label: "Usage",
    color: "var(--chart-1)",
  },
  ramUsage: {
    label: "RAM Usage",
    color: "var(--chart-1)",
  },
  ramInUse: {
    label: "RAM In Use",
    color: "var(--chart-2)",
  },
  totalRam: {
    label: "Total RAM",
    color: "var(--chart-3)",
  },
} satisfies ChartConfig;

// ------------------------------------
// Types
// ------------------------------------

interface ChartPoint {
  time: number;
  value: number;
}

interface RamChartPoint {
  time: number;
  ramUsage: number;
  ramInUse: number;
  totalRam: number;
}

// interface MetricsResponse {
//   pid: {
//     cpu: number;
//     ram: number;
//     conns: number;
//   };
//   os: {
//     cpu: number;
//     ram: number;
//     total_ram: number;
//     conns: number;
//   };
// }

// ------------------------------------
// Helpers
// ------------------------------------

function formatBytes(bytes = 0, decimals = 1): string {
  if (!bytes) return "0 Bytes";

  const k = 1024;
  const sizes = [
    "Bytes",
    "KB",
    "MB",
    "GB",
    "TB",
    "PB",
    "EB",
    "ZB",
    "YB",
  ];

  const i = Math.floor(Math.log(bytes) / Math.log(k));

  return (
    parseFloat(
      (bytes / Math.pow(k, i)).toFixed(decimals)
    ) +
    " " +
    sizes[i]
  );
}

function limitData<T>(data: T[]): T[] {
  return data.length > MAX_POINTS
    ? data.slice(-MAX_POINTS)
    : data;
}

function formatTime(timestamp: number): string {
  return new Date(timestamp).toLocaleTimeString("en-US", {
    timeZone: "Asia/Jakarta",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
}

// ------------------------------------
// Reusable Area Chart
// ------------------------------------

interface MetricAreaChartProps {
  data: ChartPoint[];
  color?: string;
}

function MetricAreaChart({
  data,
  color = "var(--color-value)",
}: MetricAreaChartProps) {
  return (
    <ChartContainer
      config={chartConfig}
      className="h-40 w-full"
    >
      <AreaChart
        data={data}
        margin={{
          top: 10,
          right: 8,
          left: 8,
          bottom: 0,
        }}
      >
        <defs>
          <linearGradient
            id="metricGradient"
            x1="0"
            y1="0"
            x2="0"
            y2="1"
          >
            <stop
              offset="5%"
              stopColor={color}
              stopOpacity={0.35}
            />
            <stop
              offset="95%"
              stopColor={color}
              stopOpacity={0.01}
            />
          </linearGradient>
        </defs>

        <CartesianGrid
          vertical={false}
          strokeDasharray="3 3"
          stroke="var(--border)"
        />

        <XAxis
          dataKey="time"
          tickFormatter={formatTime}
          tickLine={false}
          axisLine={false}
          tickMargin={8}
          minTickGap={35}
          tick={{ fontSize: 10 }}
        />

        <ChartTooltip
          content={
            <ChartTooltipContent
              labelFormatter={(_, payload) => {
                const timestamp = payload?.[0]?.payload?.time;

                return typeof timestamp === "number"
                  ? formatTime(timestamp)
                  : "";
              }}
            />
          }
        />

        <Area
          type="monotone"
          dataKey="value"
          stroke={color}
          strokeWidth={2}
          fill="url(#metricGradient)"
          isAnimationActive={false}
          connectNulls
        />
      </AreaChart>
    </ChartContainer>
  );
}

// ------------------------------------
// Main Component
// ------------------------------------

export default function MonitorInfo() {
  const [cpuSeries, setCpuSeries] = useState<ChartPoint[]>([]);
  const [ramSeries, setRamSeries] = useState<RamChartPoint[]>([]);
  const [rtimeSeries, setRtimeSeries] = useState<ChartPoint[]>([]);
  const [connsSeries, setConnsSeries] = useState<ChartPoint[]>([]);
  const [rtime, setRtime] = useState(0);
  const [pollingInterval, setPollingInterval] = useState(5000);

  const { data: metricsData } = useSWR(
    `${BackendUrlBase}/metrics`,
    async (url: string) => {
      const t0 = performance.now();
      const res = await fetch(url, {
        headers: { Accept: "application/json" },
        credentials: "include",
      });

      if (!res.ok) {
        throw new Error("Failed to fetch metrics");
      }

      const json = await res.json();

      const t1 = performance.now();
      setRtime(Math.round(t1 - t0));

      return json;
    },
    {
      ...SWRDashboardConfig,
      refreshInterval: pollingInterval,
    }
  );

  useEffect(() => {
    if (!metricsData) return;

    const time = Date.now();

    startTransition(() => {
      setCpuSeries((prev) =>
        limitData([
          ...prev,
          {
            time,
            value: Number(metricsData.pid.cpu.toFixed(1)),
          },
        ])
      );

      const ramUsage = Number(
        (metricsData.pid.ram / 1e6).toFixed(2)
      );

      const ramInUse = Number(
        (metricsData.os.ram / 1e6).toFixed(2)
      );

      const totalRam = Number(
        (metricsData.os.total_ram / 1e6).toFixed(2)
      );

      setRamSeries((prev) =>
        limitData([
          ...prev,
          {
            time,
            ramUsage,
            ramInUse,
            totalRam,
          },
        ])
      );

      setRtimeSeries((prev) =>
        limitData([
          ...prev,
          {
            time,
            value: rtime,
          },
        ])
      );

      setConnsSeries((prev) =>
        limitData([
          ...prev,
          {
            time,
            value: metricsData.pid.conns,
          },
        ])
      );
    });
  }, [metricsData, rtime]);

  return (
    <>
      <div className="mb-4 flex items-center justify-between">
        <div>
          <h2 className="text-lg font-semibold">Go Gerbang Metrics</h2>
          <p className="text-sm text-muted-foreground">Automatic metrics refresh</p>
        </div>

        <Select
          value={String(pollingInterval)}
          onValueChange={(value) => {
            setPollingInterval(Number(value));
          }}
        >
          <SelectTrigger className="w-37.5">
            <SelectValue placeholder="Refresh interval" />
          </SelectTrigger>

          <SelectContent>
            <SelectItem value="5000">5 seconds</SelectItem>
            <SelectItem value="10000">10 seconds</SelectItem>
            <SelectItem value="25000">25 seconds</SelectItem>
            <SelectItem value="60000">60 seconds</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">

        {/* Memory Usage */}

        <Card className="@container/card">
          <CardHeader>
            <CardDescription>
              Memory Usage
            </CardDescription>

            <CardTitle className="text-2xl font-bold tabular-nums @[250px]/card:text-2xl truncate">
              {formatBytes(metricsData?.pid?.ram)}

              <span className="border-s ps-1 text-sm font-semibold text-orange-400">
                {formatBytes(metricsData?.os?.ram)}
              </span>

              <span className="border-s ps-1 text-sm font-semibold text-red-500">
                {formatBytes(metricsData?.os?.total_ram)}
              </span>
            </CardTitle>
          </CardHeader>

          <CardFooter className="px-0 min-h-48 w-full">
            <ChartContainer
              config={chartConfig}
              className="h-40 w-full"
            >
              <AreaChart data={ramSeries}>
                <defs>
                  <linearGradient
                    id="ramUsageGradient"
                    x1="0"
                    y1="0"
                    x2="0"
                    y2="1"
                  >
                    <stop offset="5%" stopColor="var(--color-ramUsage)" stopOpacity={0.35} />
                    <stop offset="95%" stopColor="var(--color-ramUsage)" stopOpacity={0} />
                  </linearGradient>

                  <linearGradient
                    id="ramInUseGradient"
                    x1="0"
                    y1="0"
                    x2="0"
                    y2="1"
                  >
                    <stop offset="5%" stopColor="var(--color-ramInUse)" stopOpacity={0.25} />
                    <stop offset="95%" stopColor="var(--color-ramInUse)" stopOpacity={0} />
                  </linearGradient>

                  <linearGradient
                    id="totalRamGradient"
                    x1="0"
                    y1="0"
                    x2="0"
                    y2="1"
                  >
                    <stop offset="5%" stopColor="var(--color-totalRam)" stopOpacity={0.2} />
                    <stop offset="95%" stopColor="var(--color-totalRam)" stopOpacity={0} />
                  </linearGradient>
                </defs>

                <CartesianGrid
                  vertical={false}
                  strokeDasharray="3 3"
                />

                <XAxis
                  dataKey="time"
                  tickFormatter={formatTime}
                  tickLine={false}
                  axisLine={false}
                  tick={{ fontSize: 10 }}
                  minTickGap={35}
                />

                <ChartTooltip
                  content={<ChartTooltipContent />}
                />

                <Area
                  type="monotone"
                  dataKey="ramUsage"
                  name="RAM Usage"
                  stroke="var(--color-ramUsage)"
                  fill="url(#ramUsageGradient)"
                  strokeWidth={2}
                  isAnimationActive={false}
                />

                <Area
                  type="monotone"
                  dataKey="ramInUse"
                  name="RAM In Use"
                  stroke="var(--color-ramInUse)"
                  fill="url(#ramInUseGradient)"
                  strokeWidth={2}
                  isAnimationActive={false}
                />

                <Area
                  type="monotone"
                  dataKey="totalRam"
                  name="Total RAM"
                  stroke="var(--color-totalRam)"
                  fill="url(#totalRamGradient)"
                  strokeWidth={2}
                  isAnimationActive={false}
                />
              </AreaChart>
            </ChartContainer>
          </CardFooter>
        </Card>

        {/* CPU Usage */}

        <Card className="@container/card pb-1">
          <CardHeader>
            <CardDescription>
              CPU Usage
            </CardDescription>

            <CardTitle className="text-2xl font-bold tabular-nums @[250px]/card:text-3xl">
              {metricsData?.pid?.cpu.toFixed(1)}%

              <span className="border-s ps-1 text-sm font-normal">
                {metricsData?.os?.cpu.toFixed(1)}%
              </span>
            </CardTitle>
          </CardHeader>

          <CardFooter className="px-0">
            <MetricAreaChart data={cpuSeries} />
          </CardFooter>
        </Card>

        {/* Response Time */}

        <Card className="@container/card">
          <CardHeader>
            <CardDescription>
              Response Time
            </CardDescription>

            <CardTitle className="text-2xl font-bold tabular-nums @[250px]/card:text-3xl">
              {rtime}ms

              <span className="text-sm font-semibold">
                clients
              </span>
            </CardTitle>
          </CardHeader>

          <CardFooter className="px-0">
            <MetricAreaChart data={rtimeSeries} />
          </CardFooter>
        </Card>

        {/* Connections */}

        <Card className="@container/card">
          <CardHeader>
            <CardDescription>
              Connections
            </CardDescription>

            <CardTitle className="text-2xl font-bold tabular-nums @[250px]/card:text-3xl">
              {metricsData?.pid?.conns}

              <span className="text-sm font-semibold">
                {metricsData?.os?.conns}
              </span>
            </CardTitle>
          </CardHeader>

          <CardFooter className="px-0">
            <MetricAreaChart data={connsSeries} />
          </CardFooter>
        </Card>

      </div>
    </>
  );
}
