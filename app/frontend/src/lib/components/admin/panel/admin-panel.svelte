<script lang="ts">
  import * as Breadcrumb from "#lib/components/ui/breadcrumb/index.js";
  import * as Sidebar from "#lib/components/ui/sidebar/index.js";
  import { Separator } from "#lib/components/ui/separator/index.js";
  import ThemeToggler from "#lib/components/shared/theme-toggler.svelte";
  import type { Snippet } from "svelte";
  import { HouseIcon } from "@lucide/svelte";

  interface Props {
    children?: Snippet;
    breadcrumbs?: Array<[title: string, url?: string | undefined]>;
  }

  const { children, breadcrumbs }: Props = $props();
</script>

<header
  class="flex h-16 justify-between shrink-0 items-center gap-2 transition-[width,height] ease-linear group-has-data-[collapsible=icon]/sidebar-wrapper:h-12 pr-4"
>
  <div class="flex-1">
    <div class="flex items-center gap-2 px-4">
      <Sidebar.Trigger class="-ms-1" />
      <Separator
        orientation="vertical"
        class="me-2 data-vertical:h-4 data-vertical:self-auto"
      />
      <Breadcrumb.Root>
        <Breadcrumb.List>
          <Breadcrumb.Item class="hidden md:block">
            <Breadcrumb.Link href="/admin">
              <HouseIcon class="size-4" />
            </Breadcrumb.Link>
          </Breadcrumb.Item>
          <Breadcrumb.Separator class="hidden md:block" />
          {#each breadcrumbs as [title, url], i (url)}
            {#if i == (breadcrumbs?.length || 0) - 1}
              <Breadcrumb.Item>
                <Breadcrumb.Page>{title}</Breadcrumb.Page>
              </Breadcrumb.Item>
            {:else}
              <Breadcrumb.Item class="hidden md:block">
                <Breadcrumb.Link href={`/admin${url}`}>{title}</Breadcrumb.Link>
              </Breadcrumb.Item>
              <Breadcrumb.Separator class="hidden md:block" />
            {/if}
          {/each}
        </Breadcrumb.List>
      </Breadcrumb.Root>
    </div>
  </div>
  <ThemeToggler />
</header>
<div class="flex flex-1 flex-col gap-4 p-4 pt-0">
  {@render children?.()}
</div>
