import { lazy, Suspense, useState, type ReactNode, type CSSProperties} from "react";
import useSWR from "swr";
import { toast } from "sonner";
import {
  DndContext,
  closestCenter,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  type DragEndEvent,
} from "@dnd-kit/core";

import {
  SortableContext,
  verticalListSortingStrategy,
  sortableKeyboardCoordinates,
  useSortable,
  arrayMove,
} from "@dnd-kit/sortable";

import { CSS } from "@dnd-kit/utilities";

import {
  Check,
  GripVerticalIcon,
  RefreshCcw,
  Trash2,
  X
} from "lucide-react";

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
import { Button } from "@/components/ui/button";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Switch } from "@/components/ui/switch";

import { BackendUrlBase, FetchCsrfToken } from "@/services/baseService";
import { fetchSWR } from "@/services/use-swr-service";

import MetricsInfoSkeleton from "./metrics-info-skeleton";

// const MetricsInfo = lazy(() => import("./metrics-info"));
const MonitorDashboard = lazy(() => import("./monitor-dashboard"));
const MonitorInfo = lazy(() => import("./monitor-info"));

type InfoDataType = {
  auth_protection: boolean
  csrf_protection: boolean
  session_protection: boolean
  path: string
  rbac_protection: boolean
  service: string
  status?: boolean
  url: string
}

const CircuitBreaker = () => {
  const { data: circuitData } = useSWR(`${BackendUrlBase}/metrics/circuit`, fetchSWR, {
    refreshInterval: 60000
  });

  const [open, setOpen] = useState(false);

  const lastUpdate = circuitData?.lastStateChange ? new Date(circuitData?.lastStateChange).toLocaleString() : null;

  const handleRestart = async () => {
    toast.promise(
      (async () => {
        const getCsrf = await FetchCsrfToken();

        const res = await fetch(`${BackendUrlBase}/restart`, {
          method: "POST",
          credentials: "include",
          headers: {
            "Content-Type": "application/json",
            "X-SGCsrf-Token": getCsrf
          },
        });

        if (!res.ok) throw new Error("Request failed");
        const data = await res.json();
        if (!data.status) throw new Error(data.message || "Failed to login");
        return data;
      })(),
      {
        loading: "Waiting...",
        success: () => {
          setTimeout(() => {
            window.location.reload();
          }, 5000);
          return "Success"
        },
        error: (err) => {
          return err.message || "Failed"
        },
      }
    )
  }

  return (
    <Card className="gap-3">
      <CardHeader>
        <CardDescription>TOTAL Request</CardDescription>
        <CardTitle className="text-2xl font-bold tabular-nums @[250px]/card:text-3xl">
          {circuitData?.totalRequests?.toLocaleString()}
        </CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-2">
        <div className="flex items-center justify-between">
          <div>Success:</div>
          <div className="font-bold">{circuitData?.successThreshold}</div>
        </div>
        <div className="flex items-center justify-between">
          <div>Success On Failed:</div>
          <div>{circuitData?.successes}</div>
        </div>
        <div className="flex items-center justify-between">
          <div>Failures:</div>
          <div className="font-bold">{circuitData?.failures}</div>
        </div>
        <div className="flex items-center justify-between">
          <div>Failures Threshold:</div>
          <div>{circuitData?.failureThreshold}</div>
        </div>
        <div className="flex items-center justify-between">
          <div>Rejected:</div>
          <div className="font-bold">{circuitData?.rejectedRequests}</div>
        </div>
      </CardContent>
      <CardFooter className="flex flex-col gap-2">
        <div className="text-muted-foreground font-semibold">Last Update: {lastUpdate}</div>
        <AlertDialog open={open} onOpenChange={setOpen}>
          <AlertDialogTrigger asChild>
            <Button className="w-full" variant="destructive">
              <RefreshCcw />
              Restart GATEWAY
            </Button>
          </AlertDialogTrigger>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>Are you absolutely sure?</AlertDialogTitle>
              <AlertDialogDescription>
                This action will restart the gateway services. All services will stop temporarily and may cause downtime.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogAction>Cancel</AlertDialogAction>
              <AlertDialogCancel onClick={handleRestart}>Agree</AlertDialogCancel>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </CardFooter>
    </Card>
  )
}

type EditableInfoData = InfoDataType & {
  _dndId: string;
};

interface SortableTableRowProps {
  id: string;
  children: (dragHandle: ReactNode) => ReactNode;
}

const SortableTableRow = ({
  id,
  children,
}: SortableTableRowProps) => {
  const {
    attributes,
    listeners,
    setNodeRef,
    setActivatorNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id });

  const style: CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
    position: "relative",
    zIndex: isDragging ? 1 : undefined,
  };

  const dragHandle = (
    <Button
      ref={setActivatorNodeRef}
      type="button"
      variant="ghost"
      size="icon"
      className="h-8 w-8 cursor-grab touch-none active:cursor-grabbing"
      {...attributes}
      {...listeners}
      aria-label="Drag to reorder service"
    >
      <GripVerticalIcon className="h-4 w-4" />
    </Button>
  );

  return (
    <TableRow ref={setNodeRef} style={style}>
      {children(dragHandle)}
    </TableRow>
  );
};

const ServicesInfo = () => {
  const [edit, setEdit] = useState(false);
  const [listInfoData, setListInfoData] = useState<EditableInfoData[]>([]);

  const { data: infoData = [], mutate, isLoading } = useSWR(`${BackendUrlBase}/info`, fetchSWR, {
    refreshInterval: 60000
  });

  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: {
        distance: 5,
      },
    }),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    })
  );

  const handleEditChange = (checked: boolean) => {
    if (checked) {
      setListInfoData(
        infoData.map((item: InfoDataType) => ({
          ...item,
          _dndId: crypto.randomUUID(),
        }))
      );
    }

    setEdit(checked);
  };

  const handleProtectionChange = <K extends keyof InfoDataType>(
    field: K,
    value: InfoDataType[K],
    index: number
  ) => {
    setListInfoData((prevItems) =>
      prevItems.map((item, itemIndex) =>
        itemIndex === index
          ? {
              ...item,
              [field]: value,
            }
          : item
      )
    );
  };

  const handleAdd = () => {
    setListInfoData((prevItems) => [
      ...prevItems,
      {
        _dndId: crypto.randomUUID(),
        auth_protection: false,
        csrf_protection: false,
        session_protection: false,
        path: "",
        rbac_protection: false,
        service: "",
        status: false,
        url: "",
      },
    ]);
  };

  const handleDelete = (index: number) => {
    setListInfoData((prevItems) =>
      prevItems.filter((_, itemIndex) => itemIndex !== index)
    );
  };

  const handleCancel = () => {
    setListInfoData([]);
    setEdit(false);
  };

  const handleUpdate = () => {
    const services = listInfoData.map(
      ({ _dndId, ...service }) => service
    );

    toast.promise(
      (async () => {
        const getCsrf = await FetchCsrfToken();

        const res = await fetch(`${BackendUrlBase}/config-file`, {
          method: "POST",
          credentials: "include",
          headers: {
            "Content-Type": "application/json",
            "X-SGCsrf-Token": getCsrf,
          },
          body: JSON.stringify({ services }),
        });

        if (!res.ok) throw new Error("Request failed");

        const data = await res.json();

        if (!data.status) {
          throw new Error(data.message || "Failed to update");
        }

        return data;
      })(),
      {
        loading: "Waiting...",
        success: async () => {
          await mutate();

          setListInfoData([]);
          setEdit(false);

          return "Success";
        },
        error: async (err) => {
          // Preserve the draft so the user can retry.
          return err.message || "Failed";
        },
      }
    );
  };

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;

    if (!over || active.id === over.id) return;

    setListInfoData((items) => {
      const oldIndex = items.findIndex(
        (item) => item._dndId === active.id
      );

      const newIndex = items.findIndex(
        (item) => item._dndId === over.id
      );

      if (oldIndex === -1 || newIndex === -1) {
        return items;
      }

      return arrayMove(items, oldIndex, newIndex);
    });
  };

  const displayData = edit ? listInfoData : infoData;

  return (
    <Card className="gap-2">
      <CardHeader>
        <CardTitle>Service Info</CardTitle>
        <CardDescription>List of service gateway</CardDescription>
        <CardAction>
          <div className="flex items-center space-x-2">
            <Switch id="edit-mode" onCheckedChange={handleEditChange} checked={edit} />
            <Label htmlFor="edit-mode">Edit Mode</Label>
          </div>
        </CardAction>
      </CardHeader>
      <CardContent>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead rowSpan={2} className="w-12.5">Status</TableHead>
              <TableHead rowSpan={2} className="w-25">Service</TableHead>
              <TableHead rowSpan={2}>Path</TableHead>
              <TableHead rowSpan={2}>URL</TableHead>
              <TableHead colSpan={4} className="text-center w-50">Middleware</TableHead>
            </TableRow>
            <TableRow>
              <TableHead className="text-center">CSRF</TableHead>
              <TableHead className="text-center">Auth</TableHead>
              <TableHead className="text-center">Session</TableHead>
            </TableRow>
          </TableHeader>

          <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            onDragEnd={handleDragEnd}
          >
            <SortableContext
              items={edit ? listInfoData.map((item) => item._dndId) : []}
              strategy={verticalListSortingStrategy}
            >
              <TableBody>
                {isLoading ? (
                  <TableRow>
                    <TableCell colSpan={8} className="text-center">
                      Loading...
                    </TableCell>
                  </TableRow>
                ) : displayData.length > 0 ? (
                  displayData.map((el: InfoDataType, index: number) => {
                    const rowId = edit
                      ? (el as EditableInfoData)._dndId
                      : undefined;

                    // Share the same cell layout between normal and edit modes.
                    const rowCells = (dragHandle?: ReactNode) => (
                      <>
                        <TableCell>
                          {edit ? (
                            <div className="flex items-center gap-1">
                              {dragHandle}

                              <Button
                                variant="destructive"
                                size="icon"
                                onClick={() => handleDelete(index)}
                              >
                                <Trash2 />
                              </Button>
                            </div>
                          ) : el.status ? (
                            <Button className="bg-green-600 h-5" size="sm">
                              live
                            </Button>
                          ) : (
                            <Button variant="destructive" className="h-5" size="sm">
                              off
                            </Button>
                          )}
                        </TableCell>

                        <TableCell>
                          {edit ? (
                            <Input
                              value={el.service}
                              onChange={(e) =>
                                handleProtectionChange("service", e.target.value, index)
                              }
                            />
                          ) : (
                            el.service
                          )}
                        </TableCell>

                        <TableCell>
                          {edit ? (
                            <Input
                              value={el.path}
                              onChange={(e) =>
                                handleProtectionChange("path", e.target.value, index)
                              }
                            />
                          ) : (
                            <a
                              href={`${BackendUrlBase}${el.path}`}
                              className="underline text-blue-700 dark:text-blue-400"
                              target="_blank"
                              rel="noreferrer"
                            >
                              {el.path}
                            </a>
                          )}
                        </TableCell>

                        <TableCell>
                          {edit ? (
                            <Input
                              value={el.url}
                              onChange={(e) =>
                                handleProtectionChange("url", e.target.value, index)
                              }
                            />
                          ) : (
                            el.url
                          )}
                        </TableCell>

                        {/* CSRF */}
                        <TableCell>
                          {edit ? (
                            <div className="flex justify-center">
                              <Switch
                                checked={el.csrf_protection}
                                onCheckedChange={(checked) =>
                                  handleProtectionChange(
                                    "csrf_protection",
                                    checked,
                                    index
                                  )
                                }
                              />
                            </div>
                          ) : el.csrf_protection ? (
                            <Check className="text-green-500 mx-auto size-5" />
                          ) : (
                            <X className="text-red-500 mx-auto size-5" />
                          )}
                        </TableCell>

                        {/* Auth */}
                        <TableCell>
                          {edit ? (
                            <div className="flex justify-center">
                              <Switch
                                checked={el.auth_protection}
                                onCheckedChange={(checked) =>
                                  handleProtectionChange(
                                    "auth_protection",
                                    checked,
                                    index
                                  )
                                }
                              />
                            </div>
                          ) : el.auth_protection ? (
                            <Check className="text-green-500 mx-auto size-5" />
                          ) : (
                            <X className="text-red-500 mx-auto size-5" />
                          )}
                        </TableCell>

                        {/* Session */}
                        <TableCell>
                          {edit ? (
                            <div className="flex justify-center">
                              <Switch
                                checked={el.session_protection}
                                onCheckedChange={(checked) =>
                                  handleProtectionChange(
                                    "session_protection",
                                    checked,
                                    index
                                  )
                                }
                              />
                            </div>
                          ) : el.session_protection ? (
                            <Check className="text-green-500 mx-auto size-5" />
                          ) : (
                            <X className="text-red-500 mx-auto size-5" />
                          )}
                        </TableCell>
                      </>
                    );

                    return edit ? (
                      <SortableTableRow key={rowId} id={rowId!}>
                        {(dragHandle) => rowCells(dragHandle)}
                      </SortableTableRow>
                    ) : (
                      <TableRow key={index}>
                        {rowCells()}
                      </TableRow>
                    );
                  })
                ) : (
                  <TableRow>
                    <TableCell colSpan={8} className="text-center">
                      No Data Available
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </SortableContext>
          </DndContext>
        </Table>
        {edit && (
          <div className="flex flex-row gap-2 mt-2">
            <Button variant="outline" onClick={handleAdd}>Add</Button>
            <Button variant="outline" onClick={handleUpdate}>Save</Button>
            <Button variant="outline" onClick={handleCancel}>Cancel</Button>
          </div>
        )}
      </CardContent>
    </Card>
  )
}

export default function Dashboard() {

  return (
    <div className="grid grid-cols-4 gap-4">
      <div className="col-span-4">
        <Suspense fallback={<MetricsInfoSkeleton />}>
          <MonitorDashboard />
        </Suspense>
      </div>
      <div className="col-span-4">
        <Suspense fallback={<MetricsInfoSkeleton />}>
          <MonitorInfo />
        </Suspense>
      </div>
      <div className="col-span-4">
        <div className="mt-4 flex items-center justify-between">
          <div>
            <h2 className="text-lg font-semibold">Go Gerbang Service</h2>
          </div>
        </div>
      </div>
      <div className="col-span-4 lg:col-span-1">
        <CircuitBreaker />
      </div>
      <div className="col-span-4 lg:col-span-3">
        <ServicesInfo />
      </div>

      <div className="col-span-4">
      </div>
    </div>
  )
}
