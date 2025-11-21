<template>
  <div class="min-h-screen">
    <!-- Hero Section -->
    <section class="relative bg-gradient-to-br from-primary-600 via-primary-700 to-secondary-600 text-white py-20 overflow-hidden">
      <div class="absolute inset-0 opacity-10">
        <div class="absolute top-0 -left-4 w-72 h-72 bg-white rounded-full mix-blend-multiply filter blur-xl animate-float"></div>
        <div class="absolute top-0 -right-4 w-72 h-72 bg-purple-300 rounded-full mix-blend-multiply filter blur-xl animate-float" style="animation-delay: 2s;"></div>
        <div class="absolute -bottom-8 left-20 w-72 h-72 bg-pink-300 rounded-full mix-blend-multiply filter blur-xl animate-float" style="animation-delay: 4s;"></div>
      </div>
      
      <div class="container-custom relative z-10">
        <div class="max-w-3xl mx-auto text-center animate-fade-in">
          <h1 class="text-5xl md:text-6xl font-bold mb-6 leading-tight">
            {{ $t('home.hero_title') }}
          </h1>
          <p class="text-xl md:text-2xl mb-8 opacity-90">
            {{ $t('home.hero_subtitle') }}
          </p>
          
          <!-- Quick Action Buttons -->
          <div class="flex flex-col sm:flex-row gap-4 justify-center">
            <NuxtLink to="/announcements/create-lost" class="btn btn-primary text-lg">
              📢 {{ $t('announcement.create_lost') }}
            </NuxtLink>
            <NuxtLink to="/announcements/create-found" class="btn bg-white text-primary-600 hover:bg-gray-100 text-lg">
              🎯 {{ $t('announcement.create_found') }}
            </NuxtLink>
          </div>
        </div>
      </div>
    </section>

    <!-- Search & Filters -->
    <section class="container-custom py-8 -mt-8 relative z-20">
      <div class="bg-white rounded-2xl shadow-2xl p-6">
        <div class="flex flex-col md:flex-row gap-4">
          <div class="flex-1">
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="$t('home.search_placeholder')"
              class="input"
              @input="handleSearch"
            />
          </div>
          
          <select v-model="filters.type" class="input md:w-48" @change="loadAnnouncements">
            <option value="">{{ $t('home.all') }}</option>
            <option value="lost">{{ $t('home.lost') }}</option>
            <option value="found">{{ $t('home.found') }}</option>
          </select>
          
          <select v-model="filters.category" class="input md:w-48" @change="loadAnnouncements">
            <option value="">{{ $t('announcement.category') }}</option>
            <option v-for="cat in categories" :key="cat" :value="cat">
              {{ $t(`categories.${cat}`) }}
            </option>
          </select>
        </div>
      </div>
    </section>

    <!-- Promoted Items -->
    <section v-if="promotedItems.length" class="container-custom py-8">
      <h2 class="text-3xl font-bold mb-6 flex items-center gap-2">
        <span class="text-gradient">⭐ {{ $t('home.promoted_items') }}</span>
      </h2>
      
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <AnnouncementCard
          v-for="item in promotedItems"
          :key="item.id"
          :announcement="item"
        />
      </div>
    </section>

    <!-- Recent Items -->
    <section class="container-custom py-8">
      <h2 class="text-3xl font-bold mb-6">
        {{ $t('home.recent_items') }}
      </h2>
      
      <div v-if="loading" class="text-center py-12">
        <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
        <p class="mt-4 text-gray-600">{{ $t('common.loading') }}</p>
      </div>
      
      <div v-else-if="announcements.length" class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        <AnnouncementCard
          v-for="item in announcements"
          :key="item.id"
          :announcement="item"
        />
      </div>
      
      <div v-else class="text-center py-12">
        <p class="text-gray-500 text-lg">No announcements found</p>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="mt-8 flex justify-center gap-2">
        <button
          v-for="page in totalPages"
          :key="page"
          @click="loadPage(page)"
          class="px-4 py-2 rounded-lg transition-all"
          :class="page === currentPage ? 'bg-primary-600 text-white' : 'bg-gray-200 hover:bg-gray-300'"
        >
          {{ page }}
        </button>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
const { apiFetch } = useApi()
const { t } = useI18n()

const searchQuery = ref('')
const filters = reactive({
  type: '',
  category: '',
})

const categories = ['electronics', 'documents', 'pets', 'jewelry', 'clothing', 'bags', 'keys', 'other']

const loading = ref(false)
const announcements = ref<any[]>([])
const promotedItems = ref<any[]>([])
const currentPage = ref(1)
const totalPages = ref(1)

const loadAnnouncements = async (page = 1) => {
  loading.value = true
  try {
    const params: any = {
      page,
      per_page: 12,
    }
    
    if (filters.type) params.type = filters.type
    if (filters.category) params.category = filters.category
    if (searchQuery.value) params.search = searchQuery.value

    const response = await apiFetch<any>('/announcements', { params })
    announcements.value = response.announcements || []
    totalPages.value = response.total_pages || 1
    currentPage.value = page
  } catch (error) {
    console.error('Failed to load announcements:', error)
  } finally {
    loading.value = false
  }
}

const loadPromoted = async () => {
  try {
    const response = await apiFetch<any>('/announcements', {
      params: { promoted: true, per_page: 6 },
    })
    promotedItems.value = response.announcements || []
  } catch (error) {
    console.error('Failed to load promoted items:', error)
  }
}

const loadPage = (page: number) => {
  loadAnnouncements(page)
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

let searchTimeout: NodeJS.Timeout
const handleSearch = () => {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    loadAnnouncements()
  }, 300)
}

onMounted(() => {
  loadAnnouncements()
  loadPromoted()
})

useHead({
  title: 'Findomax - Find What\'s Lost, Return What\'s Found',
  meta: [
    { name: 'description', content: 'Global lost and found platform helping people reunite with their belongings' }
  ]
})
</script>
