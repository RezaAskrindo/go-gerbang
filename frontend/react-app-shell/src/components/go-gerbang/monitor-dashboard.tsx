import { useEffect, useState } from "react";
import {
  Area,
  AreaChart,
  CartesianGrid,
  Pie,
  PieChart,
  XAxis,
} from "recharts";

import {
  Activity,
  Cpu,
  HardDrive,
  MemoryStick,
  MessageCircleQuestionMarkIcon,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"

import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart";
import { Progress } from "@/components/ui/progress";

import { BackendUrlBase } from "@/services/baseService";
import { ProcessList } from "./monitor-process-list";

// ------------------------------------
// Types
// ------------------------------------

interface MonitorMetrics {
  collected_at: string;

  system: {
    hostname: string;
    cpu: {
      usage_percent: number;
      cores: number;
      per_core: number[];
    };
    memory: {
      used_bytes: number;
      total_bytes: number;
      available_bytes: number;
      used_percent: number;
    };
    disk: {
      device: string;
      mountpoint: string;
      used_bytes: number;
      total_bytes: number;
      free_bytes: number;
      used_percent: number;
      fstype: string;
    }[];
    process_total: number;
    processes: {
      pid: number;
      name: string;
      username: string;
      rss_bytes: number;
      threads: number;
      cpu_percent?: number
    }[];
    os: {
      cpu: number;
      ram: number;
      total_ram: number;
      load_avg: number;
      conns: number;
    };
  };
}

interface HistoryItem {
  time: string;
  cpu: number;
  ram: number;
}

// ------------------------------------
// Helpers
// ------------------------------------

const formatGB = (bytes: number) =>
  `${(bytes / 1_000_000_000).toFixed(2)} GB`;

const formatPercent = (value: number) =>
  `${value.toFixed(1)}%`;

// ------------------------------------
// Chart Config
// ------------------------------------

const cpuConfig = {
  cpu: {
    label: "CPU Usage",
    color: "var(--chart-1)",
  },
} satisfies ChartConfig;

const ramConfig = {
  ram: {
    label: "RAM Usage",
    color: "var(--chart-2)",
  },
} satisfies ChartConfig;

export default function MonitorDashboard() {
  const [metrics, setMetrics] = useState<MonitorMetrics | null>(null);
  const [history, setHistory] = useState<HistoryItem[]>([]);
  const [connected, setConnected] = useState(false);

  useEffect(() => {
    const source = new EventSource(`${BackendUrlBase}/metrics-all?stream=true`, {
      withCredentials: true,
    });

    source.onopen = () => setConnected(true);
    source.onerror = () => setConnected(false);

    source.addEventListener("metrics", (event) => {
      try {
        const data: MonitorMetrics = JSON.parse(event.data);

        setMetrics(data);

        const time = new Date(data.collected_at)
          .toLocaleTimeString();

        setHistory((previous) => [
          ...previous,
          {
            time,
            cpu: data.system.cpu.usage_percent,
            ram: data.system.memory.used_percent,
          },
        ].slice(-30));
      } catch (error) {
        console.error("Failed to parse monitor metrics:", error);
      }
    });

    return () => {
      source.close();
    };
  }, []);

  if (!metrics) {
    return (
      <div className="flex min-h-60 items-center justify-center">
        <div className="flex items-center gap-2 text-muted-foreground">
          <Activity className="size-4 animate-pulse" />
          Waiting for monitor metrics...
        </div>
      </div>
    );
  }

  const { system } = metrics;

  const cpuUsage = system.cpu.usage_percent;
  const ramUsage = system.memory.used_percent;

  const totalDiskUsed = system.disk.reduce(
    (sum, disk) => sum + disk.used_bytes,
    0
  );

  const totalDisk = system.disk.reduce(
    (sum, disk) => sum + disk.total_bytes,
    0
  );

  const diskUsage = totalDisk > 0
    ? (totalDiskUsed / totalDisk) * 100
    : 0;

  // const coreData = system.cpu.per_core.map((usage, index) => ({
  //   name: `Core ${index + 1}`,
  //   usage,
  //   fill: coreColors[index % coreColors.length],
  // }));

  return (
    <div className="space-y-6">

      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Dashboard Monitor</h2>
          <p className="text-sm text-muted-foreground">
            {system.hostname} · {system.cpu.cores} CPU Cores
          </p>
        </div>

        <div className="flex items-center gap-2 text-sm">
          <span
            className={`size-2 rounded-full ${
              connected ? "bg-green-500" : "bg-red-500"
            }`}
          />
          <span className="text-muted-foreground">
            {connected ? "Live" : "Reconnecting"}
          </span>
          <Sheet>
            <SheetTrigger asChild>
              <Button variant="ghost" size="icon"><MessageCircleQuestionMarkIcon /></Button>
            </SheetTrigger>
            <SheetContent>
              <SheetHeader>
                <SheetTitle>Detail Process</SheetTitle>
                <SheetDescription className="sr-only">
                  Make changes to your profile here. Click save when you&apos;re done.
                </SheetDescription>
              </SheetHeader>
              <div className="flex-1 min-h-0 overflow-hidden px-4">
                <ProcessList
                  processes={system.processes ?? []}
                  processTotal={system.process_total ?? 0}
                  totalRam={system.memory.total_bytes ?? 0}
                />
              </div>
              <SheetFooter>
                <SheetClose asChild>
                  <Button variant="outline">Close</Button>
                </SheetClose>
              </SheetFooter>
            </SheetContent>
          </Sheet>
        </div>
      </div>

      {/* Main Grid */}

      <div className="grid gap-4 md:grid-cols-2">

        {/* CPU Usage */}

        <Card>
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="flex items-center gap-2 text-base">
              <Cpu className="size-4 text-muted-foreground" />
              CPU Usage
            </CardTitle>

            <span className="text-xl font-bold tabular-nums">
              {formatPercent(cpuUsage)}
            </span>
          </CardHeader>

          <CardContent>
            <ChartContainer
              config={cpuConfig}
              className="h-55 w-full"
            >
              <AreaChart
                data={history}
                margin={{ left: 0, right: 8, top: 10 }}
              >
                <defs>
                  <linearGradient id="cpuGradient" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="var(--color-cpu)" stopOpacity={0.4} />
                    <stop offset="95%" stopColor="var(--color-cpu)" stopOpacity={0.02} />
                  </linearGradient>
                </defs>

                <CartesianGrid vertical={false} strokeDasharray="3 3" />

                <XAxis
                  dataKey="time"
                  tickLine={false}
                  axisLine={false}
                  tickMargin={8}
                  minTickGap={30}
                  tick={{ fontSize: 11 }}
                />

                <ChartTooltip content={<ChartTooltipContent />} />

                <Area
                  type="monotone"
                  dataKey="cpu"
                  stroke="var(--color-cpu)"
                  strokeWidth={2}
                  fill="url(#cpuGradient)"
                  isAnimationActive={false}
                />
              </AreaChart>
            </ChartContainer>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="flex items-center gap-2 text-base">
              <Cpu className="size-4 text-muted-foreground" />
              CPU Cores
            </CardTitle>

            <span className="text-xl font-bold">
              {system.cpu.cores} Cores
            </span>
          </CardHeader>

          <CardContent>
            <div className="grid grid-cols-3 gap-4 sm:grid-cols-4 lg:grid-cols-6">
              {system.cpu.per_core.map((usage, index) => (
                <div key={index} className="flex flex-col items-center gap-2">
                  <div className="relative size-20">
                    <ChartContainer
                      config={{
                        usage: {
                          label: "Usage",
                          color: "var(--chart-1)",
                        },
                        remaining: {
                          label: "Remaining",
                          color: "var(--muted)",
                        },
                      }}
                      className="size-full"
                    >
                      <PieChart>
                        <Pie
                          data={[
                            {
                              name: "Usage",
                              value: Math.min(100, Math.max(0, usage)),
                              fill: "var(--color-usage)",
                            },
                            {
                              name: "Remaining",
                              value: 100 - Math.min(100, Math.max(0, usage)),
                              fill: "var(--color-remaining)",
                            },
                          ]}
                          dataKey="value"
                          nameKey="name"
                          innerRadius={29}
                          outerRadius={39}
                          startAngle={90}
                          endAngle={-270}
                          strokeWidth={0}
                          isAnimationActive={false}
                        />
                      </PieChart>
                    </ChartContainer>

                    <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
                      <span className="text-sm font-bold tabular-nums">
                        {usage.toFixed(1)}%
                      </span>
                    </div>
                  </div>

                  <span className="text-xs text-muted-foreground">
                    Core {index + 1}
                  </span>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>

        {/* RAM Usage */}

        <Card>
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="flex items-center gap-2 text-base">
              <MemoryStick className="size-4 text-muted-foreground" />
              RAM Usage
            </CardTitle>

            <span className="text-xl font-bold tabular-nums">
              {formatPercent(ramUsage)}
            </span>
          </CardHeader>

          <CardContent>
            <ChartContainer
              config={ramConfig}
              className="h-50 w-full"
            >
              <AreaChart
                data={history}
                margin={{ left: 0, right: 8, top: 10 }}
              >
                <defs>
                  <linearGradient
                    id="ramGradient"
                    x1="0"
                    y1="0"
                    x2="0"
                    y2="1"
                  >
                    <stop
                      offset="5%"
                      stopColor="var(--color-ram)"
                      stopOpacity={0.4}
                    />
                    <stop
                      offset="95%"
                      stopColor="var(--color-ram)"
                      stopOpacity={0.02}
                    />
                  </linearGradient>
                </defs>

                <CartesianGrid
                  vertical={false}
                  strokeDasharray="3 3"
                />

                <XAxis
                  dataKey="time"
                  tickLine={false}
                  axisLine={false}
                  tickMargin={8}
                  minTickGap={30}
                  tick={{ fontSize: 11 }}
                />

                <ChartTooltip
                  content={<ChartTooltipContent />}
                />

                <Area
                  type="monotone"
                  dataKey="ram"
                  stroke="var(--color-ram)"
                  strokeWidth={2}
                  fill="url(#ramGradient)"
                  isAnimationActive={false}
                />
              </AreaChart>
            </ChartContainer>

            <div className="mt-4 flex items-center justify-between border-t pt-4">
              <div>
                <p className="text-xs text-muted-foreground">
                  Used RAM
                </p>
                <p className="text-lg font-semibold">
                  {formatGB(system.memory.used_bytes)}
                </p>
              </div>

              <div className="text-right">
                <p className="text-xs text-muted-foreground">
                  Total RAM
                </p>
                <p className="text-lg font-semibold">
                  {formatGB(system.memory.total_bytes)}
                </p>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* DISK Usage */}

        <Card>
          <CardHeader className="flex flex-row items-center justify-between">
            <CardTitle className="flex items-center gap-2 text-base">
              <HardDrive className="size-4 text-muted-foreground" />
              DISK Usage
            </CardTitle>

            <span className="text-xl font-bold tabular-nums">
              {formatPercent(diskUsage)}
            </span>
          </CardHeader>

          <CardContent className="space-y-6">

            {system.disk.map((disk) => (
              <div key={disk.device} className="space-y-2">

                <div className="flex items-center justify-between">
                  <div>
                    <p className="text-sm font-semibold">
                      {disk.device}
                    </p>
                    <p className="text-xs text-muted-foreground">
                      {disk.fstype}
                    </p>
                  </div>

                  <span className="text-sm font-semibold tabular-nums">
                    {formatPercent(disk.used_percent)}
                  </span>
                </div>

                <Progress
                  value={disk.used_percent}
                  className="h-2"
                />

                <div className="flex items-center justify-between text-xs text-muted-foreground">
                  <span>
                    {formatGB(disk.used_bytes)} used
                  </span>
                  <span>
                    {formatGB(disk.total_bytes)} total
                  </span>
                </div>

              </div>
            ))}

            <div className="flex items-center justify-between border-t pt-4">
              <div>
                <p className="text-xs text-muted-foreground">
                  Total Used
                </p>
                <p className="text-lg font-semibold">
                  {formatGB(totalDiskUsed)}
                </p>
              </div>

              <div className="text-right">
                <p className="text-xs text-muted-foreground">
                  Total Disk
                </p>
                <p className="text-lg font-semibold">
                  {formatGB(totalDisk)}
                </p>
              </div>
            </div>

          </CardContent>
        </Card>

      </div>
    </div>
  );
}
