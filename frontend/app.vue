<template>
  <div>
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </div>
</template>

<script setup lang="ts">
// Import Leaflet CSS for maps (will be used in map components)
if (process.client) {
  import('leaflet/dist/leaflet.css')
}
</script>
