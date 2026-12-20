<script lang="ts">
  import { getCurrentWindow } from "@tauri-apps/api/window";
  import { onMount } from "svelte";

  const window = getCurrentWindow();
  let maximized = $state(false);
  
  onMount(async () => {
    maximized = await window.isMaximized();
    await window.onResized(async () => {
      maximized = await window.isMaximized();
    });
  });
</script>

<div class="row" oncontextmenu={(e) => e.preventDefault()}>
  <img class="app-icon" src="/icons/app-icon.png" alt="" draggable="false" />
  <span>Chaos</span>
  <div class="drag-area" onmousedown={(e) => {e.preventDefault(); window.startDragging();}} oncontextmenu={(e) => e.preventDefault()}></div>
  <div class="controls">
    <button class="icon-btn" onclick={() => window.minimize()}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M5 12 H19" />
      </svg>
    </button>
    {#if maximized}
      <button class="icon-btn" onclick={() => {window.unmaximize(); maximized = false;}}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M5 5 H14 V8 H8 V14 H5 Z" />
          <path d="M8 8 H19 V19 H8 Z" />
        </svg>
      </button>
    {:else}
      <button class="icon-btn" onclick={() => {window.maximize(); maximized = true;}}>
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <rect x="5" y="5" width="14" height="14" rx="1" />
        </svg>
      </button>
    {/if}
    <button class="icon-btn" onclick={() => window.close()}>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
        <path d="M5 5 L19 19 M19 5 L5 19" />
      </svg>
    </button>
  </div>
</div>

<style>
  .row {
    display: flex;
    flex-direction: row;
    align-items: center;
    user-select: none;
  }
  .app-icon {
    width: 24px;
    height: 24px;
  }
  .icon-btn {
    width: 24px;
    height: 24px;
    padding: 0;
    border: none;
    background: transparent;
    color: inherit;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }
  .icon-btn svg {
    width: 100%;
    height: 100%;
    display: block;
  }
  .controls {
    display: flex;
    flex-direction: row;
  }
  span {
    margin: 0 12px;
  }
  .drag-area {
    display: flex;
    flex-direction: row;
    flex: 1;
    height: 24px;
  }
</style>
