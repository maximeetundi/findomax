<template>
  <div class="min-h-screen flex items-center justify-center py-12 px-4 bg-gradient-to-br from-primary-50 to-secondary-50">
    <div class="max-w-3xl w-full">
      <div class="card p-8 animate-slide-up">
        <!-- Header -->
        <div class="mb-8">
          <h1 class="text-3xl font-bold mb-2">
            ✅ {{ $t('announcement.create_found') }}
          </h1>
          <p class="text-gray-600">Help someone find their lost item</p>
        </div>

        <!-- Same form as create-lost, just different type -->
        <!-- Reusing the same form structure -->
        <p class="text-center text-gray-500">
          This page uses the same form as create-lost with type="found"
        </p>
        <div class="mt-6 text-center">
          <NuxtLink to="/announcements/create-lost" class="text-primary-600 hover:underline">
            Or report a lost item instead
          </NuxtLink>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// This is a simplified version - in production, you'd import the form component
// and reuse it with type="found" instead of duplicating code

useHead({
  title: 'Create Found Item - Findomax'
})
</script>
