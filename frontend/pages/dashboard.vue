<template>
  <div class="min-h-screen py-8 bg-gray-50">
    <div class="container-custom">
      <h1 class="text-3xl font-bold mb-8">📊 {{ $t('nav.dashboard') }}</h1>

      <!-- Stats Cards -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-gray-600 text-sm">Total Announcements</p>
              <p class="text-3xl font-bold mt-2">{{ stats.total }}</p>
            </div>
            <div class="text-4xl">📢</div>
          </div>
        </div>

        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-gray-600 text-sm">Active</p>
              <p class="text-3xl font-bold mt-2 text-green-600">{{ stats.active }}</p>
            </div>
            <div class="text-4xl">✅</div>
          </div>
        </div>

        <div class="card p-6">
          <div class="flex items-center justify-between">
            <div>
              <p class="text-gray-600 text-sm">Retrieved</p>
              <p class="text-3xl font-bold mt-2 text-blue-600">{{ stats.retrieved }}</p>
            </div>
            <div class="text-4xl">🎯</div>
          </div>
        </div>
      </div>

      <!-- User Info -->
      <div class="card p-6 mb-8">
        <h2 class="text-xl font-semibold mb-4">👤 Your Profile</h2>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <span class="text-gray-600">Name:</span>
            <span class="ml-2 font-medium">{{ authStore.user?.first_name }} {{ authStore.user?.last_name }}</span>
          </div>
          <div>
            <span class="text-gray-600">Email:</span>
            <span class="ml-2 font-medium">{{ authStore.user?.email }}</span>
          </div>
          <div>
            <span class="text-gray-600">Role:</span>
            <span class="ml-2">
              <span class="badge badge-primary">{{ authStore.user?.role }}</span>
            </span>
          </div>
          <div>
            <span class="text-gray-600">Member Since:</span>
            <span class="ml-2 font-medium">{{ formatDate(authStore.user?.created_at || '') }}</span>
          </div>
        </div>
      </div>

      <!-- My Announcements -->
      <div class="card p-6">
        <div class="flex items-center justify-between mb-6">
          <h2 class="text-xl font-semibold">📋 My Announcements</h2>
          <NuxtLink to="/announcements/create-lost" class="btn btn-primary">
            + New Announcement
          </NuxtLink>
        </div>

        <div v-if="loading" class="text-center py-8">
          <div class="inline-block animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600"></div>
        </div>

        <div v-else-if="announcements.length" class="space-y-4">
          <div
            v-for="item in announcements"
            :key="item.id"
            class="flex items-center gap-4 p-4 border rounded-lg hover:bg-gray-50 transition"
          >
            <img
              v-if="item.images && item.images.length"
              :src="item.images[0]"
              class="w-20 h-20 object-cover rounded-lg"
            />
            <div class="flex-1">
              <h3 class="font-semibold">{{ item.title }}</h3>
              <div class="flex gap-2 mt-1">
                <span class="badge" :class="item.type === 'lost' ? 'badge-danger' : 'badge-success'">
                  {{ item.type }}
                </span>
                <span class="badge" :class="{
                  'badge-success': item.status === 'active',
                  'badge-warning': item.status === 'pending',
                  'badge-danger': item.status === 'retrieved'
                }">
                  {{ item.status }}
                </span>
              </div>
            </div>
            <NuxtLink :to="`/announcements/${item.id}`" class="btn btn-outline">
              View
            </NuxtLink>
          </div>
        </div>

        <div v-else class="text-center py-8 text-gray-500">
          No announcements yet. Create your first one!
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { apiFetch } = useApi()
const authStore = useAuthStore()

const loading = ref(true)
const announcements = ref<any[]>([])
const stats = reactive({
  total: 0,
  active: 0,
  retrieved: 0,
})

const loadUserAnnouncements = async () => {
  loading.value = true
  try {
    const response = await apiFetch<any>('/announcements', {
      params: { user_id: authStore.user?.id, per_page: 100 },
    })
    announcements.value = response.announcements || []
    
    // Calculate stats
    stats.total = announcements.value.length
    stats.active = announcements.value.filter(a => a.status === 'active').length
    stats.retrieved = announcements.value.filter(a => a.status === 'retrieved').length
  } catch (error) {
    console.error('Failed to load announcements:', error)
  } finally {
    loading.value = false
  }
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
}

onMounted(() => {
  loadUserAnnouncements()
})

useHead({
  title: 'Dashboard - Findomax'
})
</script>
