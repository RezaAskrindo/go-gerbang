import { useMemo, useState } from "react"
import {
  Cpu,
  MemoryStick,
  Search,
  Trash2,
} from "lucide-react"

import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemTitle,
} from "@/components/ui/item"

import {
  Tabs,
  TabsList,
  TabsTrigger,
} from "@/components/ui/tabs"

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"

type Process = {
  pid: number
  name: string
  username: string
  rss_bytes: number
  threads: number
  cpu_percent?: number
}

type ProcessListProps = {
  processes: Process[]
  processTotal: number
  totalRam: number
}

type SortTab = "cpu" | "mem"

const formatBytes = (bytes: number) => {
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

export function ProcessList({
  processes,
  processTotal,
  totalRam,
}: ProcessListProps) {
  const [tab, setTab] = useState<SortTab>("cpu")
  const [search, setSearch] = useState("")

  const getUsage = (process: Process) => {
    if (tab === "cpu") {
      return process.cpu_percent ?? null
    }

    return totalRam > 0
      ? (process.rss_bytes / totalRam) * 100
      : 0
  }

  const filteredProcesses = useMemo(() => {
    const query = search.trim().toLowerCase()

    return processes
      .filter((process) => {
        if (!query) return true

        return (
          process.name.toLowerCase().includes(query) ||
          process.username.toLowerCase().includes(query) ||
          String(process.pid).includes(query)
        )
      })
      .sort((a, b) => {
        const usageA = getUsage(a)
        const usageB = getUsage(b)

        // Unknown CPU usage goes last.
        if (usageA === null) return 1
        if (usageB === null) return -1

        return usageB - usageA
      })
  }, [processes, search, tab, totalRam])

  const onKill = (pid: number) => {
    console.log(pid)
  }

  return (
    <div className="flex flex-col h-full min-h-0 gap-3">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="space-y-1">
          <h3 className="text-sm font-semibold">
            Processes
          </h3>
          <p className="text-xs text-muted-foreground">
            {processTotal} running processes
          </p>
        </div>

        <Tabs
          value={tab}
          onValueChange={(value) => setTab(value as SortTab)}
        >
          <TabsList>
            <TabsTrigger value="cpu" className="gap-1.5">
              <Cpu className="size-3.5" />
              CPU
            </TabsTrigger>

            <TabsTrigger value="mem" className="gap-1.5">
              <MemoryStick className="size-3.5" />
              MEM
            </TabsTrigger>
          </TabsList>
        </Tabs>
      </div>

      {/* Search */}
      <div className="relative">
        <Search className="absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />

        <Input
          placeholder="Filter processes..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="pl-9"
        />
      </div>

      {/* Process list */}
      <div className="flex-1 min-h-0 overflow-y-auto flex flex-col gap-1">
        {filteredProcesses.length === 0 ? (
          <div className="py-8 text-center text-sm text-muted-foreground">
            No processes found.
          </div>
        ) : (
          filteredProcesses.map((process) => {
            const usage = getUsage(process)

            return (
              <Item
                key={process.pid}
                variant="outline"
                size="sm"
                className="min-w-0"
              >
                <ItemContent className="min-w-0">
                  <ItemTitle className="min-w-0">
                    <span className="shrink-0 font-bold tabular-nums">
                      {process.pid}
                    </span>

                    <span className="shrink-0 truncate text-muted-foreground font-normal">
                      ({process.username})
                    </span>

                    <span className="min-w-0 truncate">
                      {process.name}
                    </span>
                  </ItemTitle>

                  <ItemDescription className="sr-only">
                    {process.threads} threads
                    {tab === "mem" && (
                      <> · {formatBytes(process.rss_bytes)}</>
                    )}
                  </ItemDescription>
                </ItemContent>

                <ItemActions>
                  <span className="w-16 text-right text-sm font-medium tabular-nums">
                    {usage === null
                      ? "—"
                      : `${usage.toFixed(1)}%`}
                  </span>

                  <AlertDialog>
                    <AlertDialogTrigger asChild>
                      <Button variant="ghost" size="icon" className="size-8 text-muted-foreground hover:text-destructive" aria-label={`Kill process ${process.pid}`}>
                        <Trash2 className="size-4" />
                      </Button>
                    </AlertDialogTrigger>

                    <AlertDialogContent>
                      <AlertDialogHeader>
                        <AlertDialogTitle>
                          Kill this process?
                        </AlertDialogTitle>

                        <AlertDialogDescription>
                          You are about to terminate{" "}
                          <span className="font-semibold text-foreground">
                            {process.name}
                          </span>{" "}
                          (PID: {process.pid}).

                          This action cannot be undone and may cause
                          unsaved data to be lost.
                        </AlertDialogDescription>
                      </AlertDialogHeader>

                      <AlertDialogFooter>
                        <AlertDialogCancel>
                          Cancel
                        </AlertDialogCancel>

                        <AlertDialogAction
                          onClick={() => onKill(process.pid)}
                          className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
                        >
                          Kill process
                        </AlertDialogAction>
                      </AlertDialogFooter>
                    </AlertDialogContent>
                  </AlertDialog>
                </ItemActions>
              </Item>
            )
          })
        )}
      </div>

      <p className="text-xs text-muted-foreground">
        Showing {filteredProcesses.length} of {processTotal} processes
      </p>
    </div>
  )
}
