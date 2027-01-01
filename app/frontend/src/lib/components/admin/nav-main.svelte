<script lang="ts">
  import { page } from "$app/state";
  import * as Sidebar from "#lib/components/ui/sidebar/index.js";
  import type { Component } from "svelte";
  import {
    ChartColumnIcon,
    ChartNoAxesCombinedIcon,
    ClipboardListIcon,
    LayoutDashboardIcon,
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
    isActive?: boolean;
  }

  interface GroupMenu {
    title: string;
    menus: Menu[];
  }

  function p(pattern: string): boolean {
    const path = page.url.pathname.replace("/admin", "");

    if (pattern == "/" && path == "") {
      return true;
    } else if (
      pattern.endsWith("*") &&
      path.startsWith(pattern.replace("*", ""))
    ) {
      return true;
    } else if (pattern == path) {
      return true;
    }

    return false;
  }

  const navs: GroupMenu[] = $derived([
    {
      title: "Dashboard",
      menus: [
        {
          title: "Dashboard",
          url: "/",
          icon: LayoutDashboardIcon,
          isActive: p("/"),
        },
      ],
    },
    {
      title: "Data Master",
      menus: [
        {
          title: "Data Produk",
          url: "/product",
          icon: PackageIcon,
          isActive: p("/product*"),
        },
        {
          title: "Kategori Produk",
          url: "/category",
          icon: ChartColumnIcon,
          isActive: p("/category*"),
        },
        {
          title: "Satuan Produk",
          url: "/unit",
          icon: RulerIcon,
          isActive: p("/unit*"),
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
          isActive: p("/purchase*"),
        },
        {
          title: "Data Penjualan",
          url: "/sale",
          icon: ShoppingCartIcon,
          isActive: p("/sale*"),
        },
      ],
    },
    {
      title: "Laporan",
      menus: [
        {
          title: "Laporan Penjualan",
          url: "/report/sale",
          icon: ChartColumnIcon,
          isActive: p("/report/sale*"),
        },
        {
          title: "Laporan Pembelian",
          url: "/report/purchase",
          icon: ChartNoAxesCombinedIcon,
          isActive: p("/report/purchase*"),
        },
        {
          title: "Laporan Stok",
          url: "/report/stock",
          icon: ClipboardListIcon,
          isActive: p("/report/stock*"),
        },
        {
          title: "Laporan Laba Rugi",
          url: "/report/profit-loss",
          icon: WalletIcon,
          isActive: p("/report/profit-loss*"),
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
          isActive: p("/account"),
        },
      ],
    },
  ]);
</script>

<Sidebar.Group>
  {#each navs as nav (nav.title)}
    <Sidebar.GroupLabel>{nav.title}</Sidebar.GroupLabel>
    <Sidebar.Menu class="mb-3">
      {#each nav.menus as menu (menu.title)}
        <Sidebar.MenuItem>
          <a href={menu.url == "/" ? "/admin" : `/admin${menu.url}`}>
            <Sidebar.MenuButton
              class="cursor-pointer {menu.isActive ? 'bg-primary/10!' : ''}"
            >
              {#if menu.icon}
                <menu.icon
                  class="size-4 {menu.isActive
                    ? 'text-primary'
                    : 'text-muted-foreground'}"
                />
              {/if}
              <span class={menu.isActive ? "text-primary" : ""}>
                {menu.title}
              </span>
            </Sidebar.MenuButton>
          </a>
        </Sidebar.MenuItem>
      {/each}
    </Sidebar.Menu>
  {/each}
</Sidebar.Group>
