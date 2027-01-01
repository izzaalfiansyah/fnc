<script lang="ts">
  import type { Unit } from "#/core/type/entity";
  import AdminPanelHeader from "#lib/components/admin/panel/admin-panel-header.svelte";
  import AdminPanel from "#lib/components/admin/panel/admin-panel.svelte";
  import Button from "#lib/components/ui/button/button.svelte";
  import * as Card from "#lib/components/ui/card";
  import * as DropdownMenu from "#lib/components/ui/dropdown-menu";
  import * as Table from "#lib/components/ui/table";
  import Input from "#lib/components/ui/input/input.svelte";
  import {
    EllipsisVerticalIcon,
    PenIcon,
    PlusIcon,
    RefreshCwIcon,
    TrashIcon,
  } from "@lucide/svelte";
  import {
    createTable,
    FlexRender,
    renderSnippet,
    tableFeatures,
    type ColumnDef,
  } from "@tanstack/svelte-table";
  import SearchInput from "#lib/components/shared/input/search-input.svelte";

  let data = $state<Unit[]>([
    {
      id: 1,
      name: "Kilo Gram",
      symbol: "kg",
    },
    {
      id: 2,
      name: "Ons",
      symbol: "ons",
    },
    {
      id: 3,
      name: "Gram",
      symbol: "g",
    },
  ]);

  const features = tableFeatures({});

  const columns: ColumnDef<typeof features, Unit>[] = [
    {
      accessorKey: "name",
      header: "Nama Satuan",
      cell: (info) => info.getValue(),
    },
    {
      accessorKey: "symbol",
      header: "Simbol",
      cell: (info) => info.getValue(),
    },
    {
      accessorFn: (c) => c,
      header: "Aksi",
      cell: (info) => {
        return renderSnippet(actionMenu, { unit: info.row.original });
      },
      meta: {
        right: true,
      },
    },
  ];

  const table = createTable({
    features,
    columns,
    get data() {
      return data.sort((a, b) => a.name.localeCompare(b.name));
    },
  });
</script>

{#snippet actionMenu({ unit }: { unit: Unit })}
  <DropdownMenu.Root>
    <DropdownMenu.Trigger>
      {#snippet children()}
        <Button type="button" size="icon-sm" variant="ghost">
          <EllipsisVerticalIcon class="size-4" />
        </Button>
      {/snippet}
    </DropdownMenu.Trigger>
    <DropdownMenu.Content>
      <DropdownMenu.Item>
        <PenIcon class="size-4" />
        <span>Edit</span>
      </DropdownMenu.Item>
      <DropdownMenu.Item>
        <TrashIcon class="size-4" />
        <span>Hapus</span>
      </DropdownMenu.Item>
    </DropdownMenu.Content>
  </DropdownMenu.Root>
{/snippet}

<AdminPanel breadcrumbs={[["Satuan Produk"]]}>
  <AdminPanelHeader title="Data Satuan">
    {#snippet actions()}
      <Button type="button" size="sm">
        <PlusIcon class="size-4" />
        <span> Tambah Satuan </span>
      </Button>
    {/snippet}
  </AdminPanelHeader>
  <div class="flex flex-row gap-4 items-center justify-between">
    <div class="flex-1">
      <SearchInput placeholder="Cari produk" />
    </div>
    <Button variant="outline" size="icon">
      <RefreshCwIcon class="size-4" />
    </Button>
  </div>
  <Card.Root>
    <Card.Content>
      <div class="flex flex-col gap-4">
        <Table.Root>
          <Table.Header>
            {#each table.getHeaderGroups() as headerGroup (headerGroup.id)}
              <Table.Row>
                {#each headerGroup.headers as header (header.id)}
                  <Table.Head
                    class={(header.column.columnDef.meta as any)?.right
                      ? "text-right"
                      : ""}
                  >
                    <FlexRender {header} />
                  </Table.Head>
                {/each}
              </Table.Row>
            {/each}
          </Table.Header>
          <Table.Body>
            {#each table.getRowModel().rows as row (row.id)}
              <Table.Row>
                {#each row.getAllCells() as cell (cell.id)}
                  <Table.Cell
                    class={(cell.column.columnDef.meta as any)?.right
                      ? "text-right"
                      : ""}
                  >
                    <FlexRender {cell} />
                  </Table.Cell>
                {/each}
              </Table.Row>
            {/each}
          </Table.Body>
        </Table.Root>
      </div>
    </Card.Content>
  </Card.Root>
</AdminPanel>
