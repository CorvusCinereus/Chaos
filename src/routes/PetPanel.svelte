<script lang="ts">
  import { getCurrentWindow, getAllWindows, Window } from "@tauri-apps/api/window";
  import { onMount } from "svelte";

  let petWindow: Window | null = null;

  onMount(async () => {
    petWindow = (await getAllWindows()).find((w) => w.label === "pet")??null;

    getCurrentWindow().hide();
  });
</script>

<div>
    <button onclick={() => {getCurrentWindow().hide()}}>Close</button>
    <button onclick={() => {petWindow?.close(); getCurrentWindow().close();}}>Exit</button>
</div>