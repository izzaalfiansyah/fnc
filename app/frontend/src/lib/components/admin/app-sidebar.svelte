<script lang="ts" module>
  import GalleryVerticalEndIcon from "@lucide/svelte/icons/gallery-vertical-end";

  const data: {
    user: User;
  } = {
    user: {
      id: "",
      name: "Superadmin",
      email: "superadmin@admin.com",
      createdAt: "",
      updatedAt: "",
    },
  };
</script>

<script lang="ts">
  import * as Sidebar from "#lib/components/ui/sidebar/index.js";
  import NavMain from "./nav-main.svelte";
  import NavUser from "./nav-user.svelte";
  import type { ComponentProps } from "svelte";
  import { app } from "#/core/config";
  import type { User } from "#/core/type/entity";

  let {
    ref = $bindable(null),
    collapsible = "icon",
    ...restProps
  }: ComponentProps<typeof Sidebar.Root> = $props();
</script>

<Sidebar.Root bind:ref {collapsible} {...restProps}>
  <Sidebar.Header>
    <Sidebar.MenuButton
      size="lg"
      class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
    >
      <div
        class="flex aspect-square size-8 items-center justify-center rounded-lg bg-primary text-primary-foreground"
      >
        <GalleryVerticalEndIcon class="size-4" />
      </div>
      <div class="grid flex-1 text-start text-sm leading-tight">
        <span class="truncate font-medium">
          {app.name}
        </span>
      </div>
    </Sidebar.MenuButton>
  </Sidebar.Header>
  <Sidebar.Content>
    <NavMain />
  </Sidebar.Content>
  <Sidebar.Footer>
    <NavUser user={data.user} />
  </Sidebar.Footer>
  <Sidebar.Rail />
</Sidebar.Root>
