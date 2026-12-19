<script lang="ts">
  import { getCurrentWindow } from "@tauri-apps/api/window";

  let window = getCurrentWindow();

  function onPetContextMenu(e: MouseEvent) {
    e.preventDefault();
    window.close();
  }

  function onPetMouseDown(e: MouseEvent) {
    if (e.button === 0) {
      window.startDragging();
    }
  }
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
  }
</style>