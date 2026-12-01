"use client"

import * as React from "react"
import {
  closestCenter,
  DndContext,
  KeyboardSensor,
  MouseSensor,
  TouchSensor,
  useSensor,
  useSensors,
  type DragEndEvent,
  type UniqueIdentifier,
} from "@dnd-kit/core"
import { restrictToVerticalAxis } from "@dnd-kit/modifiers"
import {
  arrayMove,
  SortableContext,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import {
  columnFilteringFeature,
  columnVisibilityFeature,
  createColumnHelper,
  createFilteredRowModel,
  createPaginatedRowModel,
  createSortedRowModel,
  FlexRender,
  rowPaginationFeature,
  rowSelectionFeature,
  rowSortingFeature,
  tableFeatures,
  useTable,
  type ColumnVisibilityState,
  type Row,
  type SortingState,
} from "@tanstack/react-table"
import { useRouter } from "next/navigation"
import { Area, AreaChart, CartesianGrid, XAxis } from "recharts"
import { toast } from "sonner"
import { z } from "zod"

import { useIsMobile } from "@/hooks/use-mobile"
import { EmptyState } from "@/components/dashboard/empty-state"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Drawer,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerFooter,
  DrawerHeader,
  DrawerTitle,
  DrawerTrigger,
} from "@/components/ui/drawer"
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Separator } from "@/components/ui/separator"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@/components/ui/tabs"
import { CreateLinkDialog } from "@/components/links/create-link-dialog"
import { DeleteLinkDialog } from "@/components/links/delete-link-dialog"
import { EditLinkDialog } from "@/components/links/edit-link-dialog"
import { ApiClientError, updateLink, type Link } from "@/lib/api-client"
import {
  ChevronDownIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ChevronsLeftIcon,
  ChevronsRightIcon,
  CircleCheckIcon,
  Columns3Icon,
  CopyIcon,
  EllipsisVerticalIcon,
  GripVerticalIcon,
  LoaderIcon,
  PencilIcon,
  PowerIcon,
  Trash2Icon,
  TrendingUpIcon,
} from "lucide-react"

// New in v9: declare the features this table uses — anything you don't
// register is tree-shaken out of the bundle.
const features = tableFeatures({
  columnFilteringFeature,
  columnVisibilityFeature,
  rowPaginationFeature,
  rowSelectionFeature,
  rowSortingFeature,
  filteredRowModel: createFilteredRowModel(),
  paginatedRowModel: createPaginatedRowModel(),
  sortedRowModel: createSortedRowModel(),
})

const columnHelper = createColumnHelper<
  typeof features,
  z.infer<typeof schema>
>()

export const schema = z.object({
  id: z.number(),
  title: z.string(),
  slug: z.string(),
  status: z.string(),
  destination: z.string(),
  clicks: z.number(),
  created_at: z.string(),
  disabled: z.boolean(),
  link: z.custom<Link>(),
})

type LinkRow = z.infer<typeof schema>

const dateFormat = new Intl.DateTimeFormat("en-US", {
  month: "short",
  day: "numeric",
  year: "numeric",
  timeZone: "UTC",
})

// A link's title is optional. With none, the short link is the row name, so a
// row never reads as blank.
function toRow(link: Link): LinkRow {
  return {
    id: link.id,
    title: link.title || `/${link.slug}`,
    slug: link.slug,
    status: link.disabled ? "Disabled" : "Active",
    destination: link.destination,
    clicks: link.click_count,
    created_at: link.created_at,
    disabled: link.disabled,
    link,
  }
}

function errorMessage(err: unknown, fallback: string) {
  return err instanceof ApiClientError ? err.message : fallback
}

// Create a separate component for the drag handle
function DragHandle({ id }: { id: number }) {
  const { attributes, listeners } = useSortable({
    id,
  })
  return (
    <Button
      {...attributes}
      {...listeners}
      variant="ghost"
      size="icon"
      className="size-7 text-muted-foreground hover:bg-transparent"
    >
      <GripVerticalIcon className="size-3 text-muted-foreground" />
      <span className="sr-only">Drag to reorder</span>
    </Button>
  )
}

function DestinationCell({ item }: { item: LinkRow }) {
  const router = useRouter()

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        const form = new FormData(event.currentTarget)
        const next = String(form.get("destination") ?? "").trim()
        if (!next || next === item.destination) return
        toast.promise(updateLink(item.id, { destination: next }), {
          loading: "Saving destination",
          success: () => {
            router.refresh()
            return "Destination saved"
          },
          error: (err) => errorMessage(err, "Could not save the destination"),
        })
      }}
    >
      <Label htmlFor={`${item.id}-destination`} className="sr-only">
        Destination
      </Label>
      <Input
        className="h-8 w-48 border-transparent bg-transparent text-right shadow-none hover:bg-input/30 focus-visible:border focus-visible:bg-background lg:w-64 dark:bg-transparent dark:hover:bg-input/30 dark:focus-visible:bg-input/30"
        name="destination"
        defaultValue={item.destination}
        key={item.destination}
        id={`${item.id}-destination`}
        aria-label={`Destination for /${item.slug}`}
      />
    </form>
  )
}

function RowActions({ item }: { item: LinkRow }) {
  const router = useRouter()
  const link = item.link
  const [editOpen, setEditOpen] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)

  async function copyShortLink() {
    try {
      await navigator.clipboard.writeText(`${window.location.origin}/${link.slug}`)
      toast.success("Short link copied")
    } catch {
      toast.error("Could not copy the short link")
    }
  }

  function toggleDisabled() {
    const next = !link.disabled
    toast.promise(updateLink(link.id, { disabled: next }), {
      loading: next ? "Disabling link" : "Enabling link",
      success: () => {
        router.refresh()
        return next ? "Link disabled" : "Link enabled"
      },
      error: (err) => errorMessage(err, "Could not update the link"),
    })
  }

  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button
              variant="ghost"
              className="flex size-8 text-muted-foreground data-open:bg-muted"
              size="icon"
            />
          }
        >
          <EllipsisVerticalIcon />
          <span className="sr-only">Open menu</span>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-44">
          <DropdownMenuItem onClick={() => setEditOpen(true)}>
            <PencilIcon />
            Edit
          </DropdownMenuItem>
          <DropdownMenuItem onClick={copyShortLink}>
            <CopyIcon />
            Copy short link
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem onClick={toggleDisabled}>
            <PowerIcon />
            {link.disabled ? "Enable" : "Disable"}
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem
            variant="destructive"
            onClick={() => setDeleteOpen(true)}
          >
            <Trash2Icon />
            Delete
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <EditLinkDialog
        linkId={link.id}
        open={editOpen}
        onOpenChange={setEditOpen}
      />
      <DeleteLinkDialog
        link={link}
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
      />
    </>
  )
}

const columns = columnHelper.columns([
  columnHelper.display({
    id: "drag",
    header: () => null,
    cell: ({ row }) => <DragHandle id={row.original.id} />,
  }),
  columnHelper.display({
    id: "select",
    header: ({ table }) => (
      <div className="flex items-center justify-center">
        <Checkbox
          checked={table.getIsAllPageRowsSelected()}
          indeterminate={
            table.getIsSomePageRowsSelected() &&
            !table.getIsAllPageRowsSelected()
          }
          onCheckedChange={(value) => table.toggleAllPageRowsSelected(!!value)}
          aria-label="Select all"
        />
      </div>
    ),
    cell: ({ row }) => (
      <div className="flex items-center justify-center">
        <Checkbox
          checked={row.getIsSelected()}
          onCheckedChange={(value) => row.toggleSelected(!!value)}
          aria-label="Select row"
        />
      </div>
    ),
    enableSorting: false,
    enableHiding: false,
  }),
  columnHelper.accessor("title", {
    header: "Title",
    cell: ({ row }) => {
      return <TableCellViewer item={row.original} />
    },
    enableHiding: false,
  }),
  columnHelper.accessor("slug", {
    header: "Slug",
    cell: ({ row }) => (
      <Badge variant="outline" className="px-1.5 font-mono text-muted-foreground">
        /{row.original.slug}
      </Badge>
    ),
  }),
  columnHelper.accessor("status", {
    header: "Status",
    cell: ({ row }) => (
      <Badge variant="outline" className="px-1.5 text-muted-foreground">
        {row.original.status === "Active" ? (
          <CircleCheckIcon className="fill-muted-foreground" />
        ) : (
          <LoaderIcon />
        )}
        {row.original.status}
      </Badge>
    ),
  }),
  columnHelper.accessor("destination", {
    header: () => <div className="w-full text-right">Destination</div>,
    cell: ({ row }) => <DestinationCell item={row.original} />,
  }),
  columnHelper.accessor("clicks", {
    header: () => <div className="w-full text-right">Clicks</div>,
    cell: ({ row }) => (
      <div className="w-16 text-right tabular-nums">
        {row.original.clicks.toLocaleString("en-US")}
      </div>
    ),
  }),
  columnHelper.accessor("created_at", {
    header: "Created",
    cell: ({ row }) => (
      <div className="whitespace-nowrap text-right text-muted-foreground tabular-nums">
        {dateFormat.format(new Date(row.original.created_at))}
      </div>
    ),
  }),
  columnHelper.display({
    id: "actions",
    cell: ({ row }) => <RowActions item={row.original} />,
  }),
])

// Every column the Columns menu may hide. Kept here because the menu lives in
// the panel header and the table instance lives inside the tab.
const hideableColumns = [
  { id: "slug", label: "slug" },
  { id: "status", label: "status" },
  { id: "destination", label: "destination" },
  { id: "clicks", label: "clicks" },
  { id: "created_at", label: "created_at" },
]

function DraggableRow({ row }: { row: Row<typeof features, LinkRow> }) {
  const { transform, transition, setNodeRef, isDragging } = useSortable({
    id: row.original.id,
  })
  return (
    <TableRow
      data-state={row.getIsSelected() && "selected"}
      data-dragging={isDragging}
      ref={setNodeRef}
      className="relative z-0 data-[dragging=true]:z-10 data-[dragging=true]:opacity-80"
      style={{
        transform: CSS.Transform.toString(transform),
        transition: transition,
      }}
    >
      {row.getVisibleCells().map((cell) => (
        <TableCell key={cell.id}>
          <FlexRender cell={cell} />
        </TableCell>
      ))}
    </TableRow>
  )
}

function LinksPanel({
  links,
  columnVisibility,
  onColumnVisibilityChange,
}: {
  links: Link[]
  columnVisibility: ColumnVisibilityState
  onColumnVisibilityChange: (next: ColumnVisibilityState) => void
}) {
  const [order, setOrder] = React.useState<number[] | null>(null)
  const [rowSelection, setRowSelection] = React.useState({})
  const [sorting, setSorting] = React.useState<SortingState>([])
  const [pagination, setPagination] = React.useState({
    pageIndex: 0,
    pageSize: 10,
  })
  const sortableId = React.useId()
  const sensors = useSensors(
    useSensor(MouseSensor, {}),
    useSensor(TouchSensor, {}),
    useSensor(KeyboardSensor, {})
  )

  // Drag order is a view preference held as ids, not a copy of the rows. A
  // refresh then wins: links that disappeared drop out, new links append, and
  // the saved fields are always the server's.
  const data = React.useMemo(() => {
    if (!order) return links
    const byId = new Map(links.map((link) => [link.id, link]))
    const moved: Link[] = []
    for (const id of order) {
      const link = byId.get(id)
      if (link) {
        moved.push(link)
        byId.delete(id)
      }
    }
    return moved.concat([...byId.values()])
  }, [links, order])

  const rows = React.useMemo(() => data.map(toRow), [data])
  const dataIds = React.useMemo<UniqueIdentifier[]>(
    () => data?.map(({ id }) => id) || [],
    [data]
  )

  const table = useTable({
    features,
    data: rows,
    columns,
    state: {
      sorting,
      columnVisibility,
      rowSelection,
      pagination,
    },
    getRowId: (row) => row.id.toString(),
    enableRowSelection: true,
    onRowSelectionChange: setRowSelection,
    onSortingChange: setSorting,
    onColumnVisibilityChange: (updater) => {
      onColumnVisibilityChange(
        typeof updater === "function" ? updater(columnVisibility) : updater
      )
    },
    onPaginationChange: setPagination,
  })

  function handleDragEnd(event: DragEndEvent) {
    const { active, over } = event
    if (active && over && active.id !== over.id) {
      const ids = dataIds.slice()
      const oldIndex = ids.indexOf(active.id)
      const newIndex = ids.indexOf(over.id)
      setOrder(arrayMove(ids, oldIndex, newIndex) as number[])
    }
  }

  return (
    <div className="relative flex flex-col gap-4 overflow-auto px-4 lg:px-6">
      <div className="overflow-hidden rounded-lg border">
        <DndContext
          collisionDetection={closestCenter}
          modifiers={[restrictToVerticalAxis]}
          onDragEnd={handleDragEnd}
          sensors={sensors}
          id={sortableId}
        >
          <Table>
            <TableHeader className="sticky top-0 z-10 bg-muted">
              {table.getHeaderGroups().map((headerGroup) => (
                <TableRow key={headerGroup.id}>
                  {headerGroup.headers.map((header) => {
                    return (
                      <TableHead key={header.id} colSpan={header.colSpan}>
                        {header.isPlaceholder ? null : (
                          <FlexRender header={header} />
                        )}
                      </TableHead>
                    )
                  })}
                </TableRow>
              ))}
            </TableHeader>
            <TableBody className="**:data-[slot=table-cell]:first:w-8">
              {table.getRowModel().rows?.length ? (
                <SortableContext
                  items={dataIds}
                  strategy={verticalListSortingStrategy}
                >
                  {table.getRowModel().rows.map((row) => (
                    <DraggableRow key={row.id} row={row} />
                  ))}
                </SortableContext>
              ) : (
                <TableRow>
                  <TableCell
                    colSpan={columns.length}
                    className="h-24 text-center"
                  >
                    No results.
                  </TableCell>
                </TableRow>
              )}
            </TableBody>
          </Table>
        </DndContext>
      </div>
      <div className="flex items-center justify-between px-4">
        <div className="hidden flex-1 text-sm text-muted-foreground tabular-nums lg:flex">
          {table.getFilteredSelectedRowModel().rows.length} of{" "}
          {table.getFilteredRowModel().rows.length} row(s) selected.
        </div>
        <div className="flex w-full items-center gap-8 lg:w-fit">
          <div className="hidden items-center gap-2 lg:flex">
            <Label htmlFor="rows-per-page" className="text-sm font-medium">
              Rows per page
            </Label>
            <Select
              value={`${table.state.pagination.pageSize}`}
              onValueChange={(value) => {
                table.setPageSize(Number(value))
              }}
              items={[10, 20, 30, 40, 50].map((pageSize) => ({
                label: `${pageSize}`,
                value: `${pageSize}`,
              }))}
            >
              <SelectTrigger size="sm" className="w-20" id="rows-per-page">
                <SelectValue placeholder={table.state.pagination.pageSize} />
              </SelectTrigger>
              <SelectContent side="top">
                <SelectGroup>
                  {[10, 20, 30, 40, 50].map((pageSize) => (
                    <SelectItem key={pageSize} value={`${pageSize}`}>
                      {pageSize}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
          </div>
          <div className="flex w-fit items-center justify-center text-sm font-medium tabular-nums">
            Page {table.state.pagination.pageIndex + 1} of{" "}
            {table.getPageCount()}
          </div>
          <div className="ml-auto flex items-center gap-2 lg:ml-0">
            <Button
              variant="outline"
              className="hidden h-8 w-8 p-0 lg:flex"
              onClick={() => table.setPageIndex(0)}
              disabled={!table.getCanPreviousPage()}
            >
              <span className="sr-only">Go to first page</span>
              <ChevronsLeftIcon />
            </Button>
            <Button
              variant="outline"
              className="size-8"
              size="icon"
              onClick={() => table.previousPage()}
              disabled={!table.getCanPreviousPage()}
            >
              <span className="sr-only">Go to previous page</span>
              <ChevronLeftIcon />
            </Button>
            <Button
              variant="outline"
              className="size-8"
              size="icon"
              onClick={() => table.nextPage()}
              disabled={!table.getCanNextPage()}
            >
              <span className="sr-only">Go to next page</span>
              <ChevronRightIcon />
            </Button>
            <Button
              variant="outline"
              className="hidden size-8 lg:flex"
              size="icon"
              onClick={() => table.setPageIndex(table.getPageCount() - 1)}
              disabled={!table.getCanNextPage()}
            >
              <span className="sr-only">Go to last page</span>
              <ChevronsRightIcon />
            </Button>
          </div>
        </div>
      </div>
    </div>
  )
}

const tabs = [
  { value: "all", label: "All links" },
  { value: "active", label: "Active" },
  { value: "disabled", label: "Disabled" },
  { value: "top", label: "Most clicks" },
] as const

type TabValue = (typeof tabs)[number]["value"]

export function DataTable({
  links,
  canCreate,
}: {
  links: Link[]
  canCreate: boolean
}) {
  const [tab, setTab] = React.useState<TabValue>("all")
  const [columnVisibility, setColumnVisibility] =
    React.useState<ColumnVisibilityState>({})

  const active = React.useMemo(
    () => links.filter((link) => !link.disabled),
    [links]
  )
  const disabled = React.useMemo(
    () => links.filter((link) => link.disabled),
    [links]
  )
  const top = React.useMemo(
    () => [...links].sort((a, b) => b.click_count - a.click_count),
    [links]
  )

  const byTab: Record<TabValue, Link[]> = {
    all: links,
    active,
    disabled,
    top,
  }

  return (
    <Tabs
      value={tab}
      onValueChange={(value) => setTab(value as TabValue)}
      className="w-full flex-col justify-start gap-6"
    >
      <div className="flex items-center justify-between px-4 lg:px-6">
        <Label htmlFor="view-selector" className="sr-only">
          View
        </Label>
        <Select
          value={tab}
          onValueChange={(value) => setTab(value as TabValue)}
          items={tabs.map(({ value, label }) => ({ label, value }))}
        >
          <SelectTrigger
            className="flex w-fit @4xl/main:hidden"
            size="sm"
            id="view-selector"
          >
            <SelectValue placeholder="Select a view" />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              {tabs.map(({ value, label }) => (
                <SelectItem key={value} value={value}>
                  {label}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
        <TabsList className="hidden **:data-[slot=badge]:size-5 **:data-[slot=badge]:rounded-full **:data-[slot=badge]:bg-muted-foreground/30 **:data-[slot=badge]:px-1 @4xl/main:flex">
          <TabsTrigger value="all">All links</TabsTrigger>
          <TabsTrigger value="active">
            Active{" "}
            <Badge variant="secondary" className="tabular-nums">
              {active.length}
            </Badge>
          </TabsTrigger>
          <TabsTrigger value="disabled">
            Disabled{" "}
            <Badge variant="secondary" className="tabular-nums">
              {disabled.length}
            </Badge>
          </TabsTrigger>
          <TabsTrigger value="top">Most clicks</TabsTrigger>
        </TabsList>
        <div className="flex items-center gap-2">
          <DropdownMenu>
            <DropdownMenuTrigger
              render={<Button variant="outline" size="sm" />}
            >
              <Columns3Icon data-icon="inline-start" />
              Columns
              <ChevronDownIcon data-icon="inline-end" />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-40">
              {hideableColumns.map((column) => (
                <DropdownMenuCheckboxItem
                  key={column.id}
                  className="capitalize"
                  checked={columnVisibility[column.id] !== false}
                  onCheckedChange={(value) =>
                    setColumnVisibility((current) => ({
                      ...current,
                      [column.id]: !!value,
                    }))
                  }
                >
                  {column.label}
                </DropdownMenuCheckboxItem>
              ))}
            </DropdownMenuContent>
          </DropdownMenu>
          <CreateLinkDialog disabled={!canCreate} label="New link" />
        </div>
      </div>
      {tabs.map(({ value }) => (
        <TabsContent
          key={value}
          value={value}
          className="flex flex-col overflow-auto"
        >
          <LinksPanel
            links={byTab[value]}
            columnVisibility={columnVisibility}
            onColumnVisibilityChange={setColumnVisibility}
          />
        </TabsContent>
      ))}
    </Tabs>
  )
}

const chartConfig = {
  clicks: {
    label: "Clicks",
    color: "var(--primary)",
  },
} satisfies ChartConfig

type DayPoint = { day: string; clicks: number }
type StatsState =
  | { key: string; days: DayPoint[] }
  | { key: string; error: string }

// Date-only keys parse as UTC midnight; formatting them in the runtime zone
// would shift the label a day west of UTC and differ between server and client.
function dayLabel(value: string) {
  return new Date(value).toLocaleDateString("en-US", {
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  })
}

// The stats endpoint returns one bucket per day already, but the drawer also
// draws windows the endpoint may not have filled, and a one-point chart reads
// as broken. This pads the window with zero days so the area rises from the
// baseline either way.
function fillDays(points: DayPoint[], count: number): DayPoint[] {
  const byDay = new Map(points.map((point) => [point.day, point.clicks]))
  const now = new Date()
  const end = Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate())
  const out: DayPoint[] = []
  for (let offset = count - 1; offset >= 0; offset--) {
    const day = new Date(end - offset * 86_400_000).toISOString().slice(0, 10)
    out.push({ day, clicks: byDay.get(day) ?? 0 })
  }
  return out
}

function TableCellViewer({ item }: { item: LinkRow }) {
  const isMobile = useIsMobile()
  const router = useRouter()
  const [open, setOpen] = React.useState(false)
  const [stats, setStats] = React.useState<StatsState | null>(null)
  const [pending, setPending] = React.useState(false)
  const requestKey = open ? String(item.id) : null
  const current = stats?.key === requestKey ? stats : null
  const days = current && "days" in current ? current.days : null
  const statsError = current && "error" in current ? current.error : ""

  // Stats load when the drawer opens, not during the table render: a page of
  // ten links would otherwise fire ten extra requests nobody asked for. The
  // result is keyed by link so a reopened drawer never shows stale numbers.
  React.useEffect(() => {
    if (!open) return
    const key = String(item.id)
    let cancelled = false

    fetch(`/api/links/${item.id}/stats?range=30d`, {
      headers: { accept: "application/json" },
    })
      .then(async (res) => {
        if (!res.ok) throw new Error("stats")
        return (await res.json()) as { clicks_by_day: DayPoint[] }
      })
      .then((body) => {
        if (cancelled) return
        setStats({ key, days: body.clicks_by_day })
      })
      .catch(() => {
        if (cancelled) return
        setStats({ key, error: "Could not load the click history." })
      })

    return () => {
      cancelled = true
    }
  }, [open, item.id])

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setPending(true)
    try {
      await updateLink(item.id, {
        title: String(form.get("title") ?? ""),
        destination: String(form.get("destination") ?? ""),
        disabled: form.get("status") === "Disabled",
      })
      toast.success("Link saved")
      setOpen(false)
      router.refresh()
    } catch (err) {
      toast.error(errorMessage(err, "Could not save the link"))
    } finally {
      setPending(false)
    }
  }

  const hasClicks = days !== null && days.some((point) => point.clicks > 0)

  return (
    <Drawer
      swipeDirection={isMobile ? "down" : "right"}
      open={open}
      onOpenChange={setOpen}
    >
      <DrawerTrigger
        render={
          <Button
            variant="link"
            className="w-fit px-0 text-left text-foreground"
          />
        }
      >
        {item.title}
      </DrawerTrigger>
      <DrawerContent>
        <DrawerHeader className="gap-1">
          <DrawerTitle>{item.title}</DrawerTitle>
          <DrawerDescription>{item.destination}</DrawerDescription>
        </DrawerHeader>
        <div className="flex flex-col gap-4 overflow-y-auto px-4 text-sm">
          {!isMobile && (
            <>
              {statsError ? (
                <EmptyState title="Click history unavailable">
                  {statsError}
                </EmptyState>
              ) : days === null ? (
                <div className="flex min-h-48 items-center justify-center text-muted-foreground">
                  Loading clicks…
                </div>
              ) : hasClicks ? (
                <ChartContainer config={chartConfig}>
                  <AreaChart
                    accessibilityLayer
                    data={fillDays(days, 30)}
                    margin={{
                      left: 0,
                      right: 10,
                    }}
                  >
                    <CartesianGrid vertical={false} />
                    <XAxis
                      dataKey="day"
                      tickLine={false}
                      axisLine={false}
                      tickMargin={8}
                      tickFormatter={dayLabel}
                      hide
                    />
                    <ChartTooltip
                      cursor={false}
                      content={
                        <ChartTooltipContent
                          indicator="dot"
                          labelFormatter={(value) => dayLabel(value as string)}
                        />
                      }
                    />
                    <Area
                      dataKey="clicks"
                      type="natural"
                      fill="var(--color-clicks)"
                      fillOpacity={0.6}
                      stroke="var(--color-clicks)"
                      stackId="a"
                    />
                  </AreaChart>
                </ChartContainer>
              ) : (
                <EmptyState title="No clicks in the last 30 days">
                  Share the short link and the clicks show up here.
                </EmptyState>
              )}
              <Separator />
              <div className="grid gap-2">
                <div className="flex gap-2 leading-none font-medium tabular-nums">
                  {item.clicks.toLocaleString("en-US")} clicks all time{" "}
                  <TrendingUpIcon className="size-4" />
                </div>
                <div className="text-muted-foreground">
                  Bots are excluded. The chart covers the last 30 days.
                </div>
              </div>
              <Separator />
            </>
          )}
          <form
            className="flex flex-col gap-4"
            onSubmit={onSubmit}
            id={`edit-link-${item.id}`}
          >
            <div className="flex flex-col gap-3">
              <Label htmlFor="title">Title</Label>
              <Input id="title" name="title" defaultValue={item.title} />
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="flex flex-col gap-3">
                <Label htmlFor="destination">Destination</Label>
                <Input
                  id="destination"
                  name="destination"
                  defaultValue={item.destination}
                />
              </div>
              <div className="flex flex-col gap-3">
                <Label htmlFor="status">Status</Label>
                <Select
                  defaultValue={item.status}
                  name="status"
                  items={[
                    { label: "Active", value: "Active" },
                    { label: "Disabled", value: "Disabled" },
                  ]}
                >
                  <SelectTrigger id="status" className="w-full">
                    <SelectValue placeholder="Select a status" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectGroup>
                      <SelectItem value="Active">Active</SelectItem>
                      <SelectItem value="Disabled">Disabled</SelectItem>
                    </SelectGroup>
                  </SelectContent>
                </Select>
              </div>
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="flex flex-col gap-3">
                <Label htmlFor="slug">Slug</Label>
                <Input id="slug" defaultValue={`/${item.slug}`} readOnly />
              </div>
              <div className="flex flex-col gap-3">
                <Label htmlFor="clicks">Clicks</Label>
                <Input
                  id="clicks"
                  defaultValue={item.clicks.toLocaleString("en-US")}
                  readOnly
                  className="tabular-nums"
                />
              </div>
            </div>
          </form>
        </div>
        <DrawerFooter>
          <Button type="submit" form={`edit-link-${item.id}`} disabled={pending}>
            {pending ? "Saving…" : "Submit"}
          </Button>
          <DrawerClose render={<Button variant="outline" />}>Done</DrawerClose>
        </DrawerFooter>
      </DrawerContent>
    </Drawer>
  )
}