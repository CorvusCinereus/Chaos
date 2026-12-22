<script lang="ts">
  import { emit } from "@tauri-apps/api/event";

  const { dark } = $props();
</script>

<div>
  <button onclick={() => emit("change-theme")}>Change</button>
</div>
