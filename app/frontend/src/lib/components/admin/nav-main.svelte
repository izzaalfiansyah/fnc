<script lang="ts">
  import * as Sidebar from "#lib/components/ui/sidebar/index.js";
  import type { Component } from "svelte";
  import {
    ChartColumnIcon,
    ChartNoAxesCombinedIcon,
    ClipboardListIcon,
    MaterialRollIcon,
    PackageIcon,
    RulerIcon,
    ShoppingBagIcon,
    ShoppingCartIcon,
    UserIcon,
    WalletIcon,
  } from "@lucide/svelte";

  interface Menu {
    title: string;
    url: string;
    icon?: Component;
    items?: Menu[];
  }

  interface GroupMenu {
    title: string;
    menus: Menu[];
  }

  const navs: GroupMenu[] = [
    {
      title: "Data Master",
      menus: [
        {
          title: "Data Produk",
          url: "/product",
          icon: PackageIcon,
        },
        {
          title: "Kategori Produk",
          url: "/category",
          icon: ChartColumnIcon,
        },
        {
          title: "Satuan Produk",
          url: "/unit",
          icon: RulerIcon,
        },
      ],
    },
    {
      title: "Transaksi",
      menus: [
        {
          title: "Data Pembelian",
          url: "/purchase",
          icon: ShoppingBagIcon,
        },
        {
          title: "Data Penjualan",
          url: "/sale",
          icon: ShoppingCartIcon,
        },
      ],
    },
    {
      title: "Laporan",
      menus: [
        {
          title: "Laporan Penjualan",
          url: "/report/sales",
          icon: ChartColumnIcon,
        },
        {
          title: "Laporan Pembelian",
          url: "/report/purchases",
          icon: ChartNoAxesCombinedIcon,
        },
        {
          title: "Laporan Stok",
          url: "/report/stock",
          icon: ClipboardListIcon,
        },
        {
          title: "Laporan Laba Rugi",
          url: "/report/profit-loss",
          icon: WalletIcon,
        },
      ],
    },
    {
      title: "Pengaturan",
      menus: [
        {
          title: "Akun",
          url: "/account",
          icon: UserIcon,
        },
      ],
    },
  ];
</script>

<Sidebar.Group>
  {#each navs as nav (nav.title)}
    <Sidebar.GroupLabel>{nav.title}</Sidebar.GroupLabel>
    <Sidebar.Menu class="mb-3">
      {#each nav.menus as menu (menu.title)}
        <Sidebar.MenuItem>
          <Sidebar.MenuButton>
            {#if menu.icon}
              <menu.icon class="size-4 text-muted-foreground" />
            {/if}
            <span>{menu.title}</span>
          </Sidebar.MenuButton>
        </Sidebar.MenuItem>
      {/each}
    </Sidebar.Menu>
  {/each}
</Sidebar.Group>
