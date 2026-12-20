<script lang="ts">
  import { getCurrentWindow } from "@tauri-apps/api/window";

  let window = getCurrentWindow();
  let maximized = $state(false);
</script>

<div class="row" onmousedown={(e) => {e.preventDefault(); window.startDragging();}}>
  <img class="app-icon" src="/icons/app-icon.png" alt="" draggable="false" oncontextmenu={(e) => {e.preventDefault();}}>
  <span oncontextmenu={(e) => {e.preventDefault()}}>Chaos</span>
  <svg class="icon-btn" onclick={() => {window.minimize()}} oncontextmenu={(e) => {e.preventDefault();}} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M5 12 H19" />
  </svg>
  {#if maximized}
    <svg class="icon-btn" onclick={() => {window.unmaximize(); maximized = false;}} oncontextmenu={(e) => {e.preventDefault();}} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
      <path d="M5 5 H14 V8 H8 V14 H5 Z" />
      <path d="M8 8 H19 V19 H8 Z" />
    </svg>
  {:else}
    <svg class="icon-btn" onclick={() => {window.maximize(); maximized = true;}} oncontextmenu={(e) => {e.preventDefault();}} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
      <rect x="5" y="5" width="14" height="14" rx="1" />
    </svg>
  {/if}
  <svg class="icon-btn" onclick={() => {window.close()}} oncontextmenu={(e) => {e.preventDefault();}} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
    <path d="M5 5 L19 19 M19 5 L5 19" />
  </svg>
</div>

<style>
  .row {
    display: flex;
    flex-direction: row;
  }
  .app-icon {
    width: 24px;
    height: 24px;
  }
  .icon-btn {
    width: 24px;
    height: 24px;
  }
  span {
    margin: 0 12px;
  }
</style>