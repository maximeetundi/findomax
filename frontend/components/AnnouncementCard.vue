<template>
  <NuxtLink
    :to="`/announcements/${announcement.id}`"
    class="card card-hover block group"
  >
    <!-- Image -->
    <div class="relative h-56 bg-gray-200 overflow-hidden">
      <img
        v-if="announcement.images && announcement.images.length"
        :src="announcement.images[0]"
        :alt="announcement.title"
        class="w-full h-full object-cover group-hover:scale-110 transition-transform duration-300"
      />
      <div v-else class="w-full h-full flex items-center justify-center">
        <span class="text-6xl">📦</span>
      </div>
      
      <!-- Badges Overlay -->
      <div class="absolute top-3 left-3 flex flex-wrap gap-2">
        <span
          class="badge"
          :class="announcement.type === 'lost' ? 'badge-danger' : 'badge-success'"
        >
          {{ announcement.type === 'lost' ? '❌ Lost' : '✅ Found' }}
        </span>
        
        <span v-if="announcement.promoted && isPromoted" class="badge badge-promoted">
          ⭐ Promoted
        </span>
        
        <span v-if="announcement.deposited_police" class="badge badge-police">
          👮 Police
        </span>
      </div>
    </div>
    
    <!-- Content -->
    <div class="p-5">
      <h3 class="text-xl font-bold mb-2 line-clamp-2 group-hover:text-primary-600 transition-colors">
        {{ announcement.title }}
      </h3>
      
      <p class="text-gray-600 text-sm mb-4 line-clamp-2">
        {{ announcement.description }}
      </p>
      
      <!-- Category & Location -->
      <div class="flex flex-wrap gap-2 mb-3">
        <span class="badge badge-primary">
          {{ announcement.category }}
        </span>
        <span class="badge badge-secondary">
          📍 {{ announcement.city }}, {{ announcement.country }}
        </span>
      </div>
      
      <!-- Date -->
      <div class="text-xs text-gray-500">
        {{ formatDate(announcement.created_at) }}
      </div>
    </div>
  </NuxtLink>
</template>

<script setup lang="ts">
interface Props {
  announcement: any
}

const props = defineProps<Props>()

const isPromoted = computed(() => {
  if (!props.announcement.promoted || !props.announcement.promoted_until) {
    return false
  }
  return new Date(props.announcement.promoted_until) > new Date()
})

const formatDate = (dateString: string) => {
  const date = new Date(dateString)
  const now = new Date()
  const diffMs = now.getTime() - date.getTime()
  const diffDays = Math.floor(diffMs / (1000 * 60 * 60 * 24))
  
  if (diffDays === 0) return 'Today'
  if (diffDays === 1) return 'Yesterday'
  if (diffDays < 7) return `${diffDays} days ago`
  if (diffDays < 30) return `${Math.floor(diffDays / 7)} weeks ago`
  
  return date.toLocaleDateString()
}
</script>
