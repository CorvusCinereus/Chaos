<script lang="ts">
  import { getCurrentWindow } from "@tauri-apps/api/window";
</script>

<div>
  <button onclick={() => getCurrentWindow().close()}>Close</button>
</div>

<style>
  div {
    background-color: transparent;
  }
</style>