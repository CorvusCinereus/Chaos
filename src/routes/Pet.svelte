<script lang="ts">
  import { getAllWindows, getCurrentWindow, PhysicalPosition, Window } from "@tauri-apps/api/window";
  import { onMount } from "svelte";

  let window = getCurrentWindow();
  let petPanelWindow: Window | null = null;

  async function onPetContextMenu(e: MouseEvent) {
    e.preventDefault();
    
    if (!await (petPanelWindow?.isVisible())) {
      const petPos = await window.innerPosition();
      const panelSize = await petPanelWindow?.innerSize();
      await petPanelWindow?.setPosition(
        new PhysicalPosition(
          petPos.x - (panelSize?.width??0),
          petPos.y - (panelSize?.height??0),
        ),
      );
      await petPanelWindow?.show();
    }
  }

  function onPetMouseDown(e: MouseEvent) {
    e.preventDefault();

    if (e.button === 0) {
      window.startDragging();
    }
  }

  onMount(async () => {
    petPanelWindow = (await getAllWindows()).find((w) => w.label === "pet_panel")??null;
  });
</script>

<div>
  <img class="pet_gif" src="/chaos/gif/normal.gif" alt="" draggable="false" onmousedown={onPetMouseDown} oncontextmenu={onPetContextMenu}>
</div>

<style>
  div {
    background-color: transparent;
  }

  .pet_gif {
    position: fixed;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
    user-select: none;
    -webkit-user-select: none;
    -webkit-user-drag: none;
    -moz-user-select: none;
    pointer-events: auto;
  }
</style>