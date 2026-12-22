<script lang="ts">
  import { getCurrentWindow } from "@tauri-apps/api/window";
  import Pet from "./Pet.svelte";
  import Agent from "./Agent.svelte";
  import PetPanel from "./PetPanel.svelte";
  import { onMount } from "svelte";

  const windowLabel = getCurrentWindow().label;
  let dark = $state(false);

  onMount(() => {
    document.addEventListener("contextmenu", (e) => {
      e.preventDefault();
    });
  });
</script>

{#if windowLabel === "main"}
  <Agent dark={dark}></Agent>
{:else if windowLabel === "pet_panel"}
  <PetPanel dark={dark}></PetPanel>
{:else if windowLabel === "pet"}
  <Pet></Pet>
{/if}