<script lang="ts">
  import { getCurrentWindow } from "@tauri-apps/api/window";
  import Pet from "./Pet.svelte";
  import Agent from "./Agent.svelte";
  import PetPanel from "./PetPanel.svelte";
  import { onMount } from "svelte";
  import { listen } from "@tauri-apps/api/event";

  const windowLabel = getCurrentWindow().label;
  let dark = $state(false);

  onMount(() => {
    document.addEventListener("contextmenu", (e) => {
      e.preventDefault();
    });

    listen("change-theme", () => {
      dark = !dark;
    });
  });
</script>

{#if windowLabel === "main"}
  <Agent {dark}></Agent>
{:else if windowLabel === "pet_panel"}
  <PetPanel {dark}></PetPanel>
{:else if windowLabel === "pet"}
  <Pet></Pet>
{/if}
