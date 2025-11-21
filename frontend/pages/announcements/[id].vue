<template>
  <div class="min-h-screen py-8">
    <div v-if="loading" class="container-custom text-center py-20">
      <div class="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600"></div>
    </div>

    <div v-else-if="announcement" class="container-custom">
      <!-- Back Button -->
      <button @click="$router.back()" class="mb-6 text-primary-600 hover:text-primary-700 flex items-center gap-2">
        ← Back to list
      </button>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <!-- Main Content -->
        <div class="lg:col-span-2">
          <div class="card p-8">
            <!-- Header -->
            <div class="mb-6">
              <div class="flex items-start justify-between mb-4">
                <div>
                  <h1 class="text-3xl font-bold mb-2">{{ announcement.title }}</h1>
                  <div class="flex flex-wrap gap-2">
                    <span
                      class="badge"
                      :class="announcement.type === 'lost' ? 'badge-danger' : 'badge-success'"
                    >
                      {{ announcement.type === 'lost' ? '❌ Lost' : '✅ Found' }}
                    </span>
                    
                    <span v-if="isPromoted" class="badge badge-promoted">
                      ⭐ Promoted
                    </span>
                    
                    <span v-if="announcement.deposited_police" class="badge badge-police">
                      👮 At Police Office
                    </span>

                    <span class="badge badge-primary">
                      {{ announcement.category }}
                    </span>
                  </div>
                </div>
              </div>

              <!-- Images Gallery -->
              <div v-if="announcement.images && announcement.images.length" class="mb-6">
                <div class="grid grid-cols-2 md:grid-cols-3 gap-4">
                  <img
                    v-for="(img, idx) in announcement.images"
                    :key="idx"
                    :src="img"
                    :alt="`Image ${idx + 1}`"
                    class="w-full h-48 object-cover rounded-lg cursor-pointer hover:opacity-90 transition"
                  />
                </div>
              </div>

              <!-- Description -->
              <div class="prose max-w-none">
                <p class="text-gray-700 whitespace-pre-line">{{ announcement.description }}</p>
              </div>
            </div>

            <!-- Location Info -->
            <div class="border-t pt-6 mt-6">
              <h3 class="text-lg font-semibold mb-4">📍 Location</h3>
              <div class="grid grid-cols-2 gap-4 text-sm">
                <div>
                  <span class="text-gray-600">Country:</span>
                  <span class="ml-2 font-medium">{{ announcement.country }}</span>
                </div>
                <div>
                  <span class="text-gray-600">City:</span>
                  <span class="ml-2 font-medium">{{ announcement.city }}</span>
                </div>
                <div v-if="announcement.neighborhood" class="col-span-2">
                  <span class="text-gray-600">Neighborhood:</span>
                  <span class="ml-2 font-medium">{{ announcement.neighborhood }}</span>
                </div>
                <div v-if="announcement.address" class="col-span-2">
                  <span class="text-gray-600">Address:</span>
                  <span class="ml-2 font-medium">{{ announcement.address }}</span>
                </div>
              </div>

              <!-- Map placeholder -->
              <div class="mt-4 h-64 bg-gray-200 rounded-lg flex items-center justify-center">
                <span class="text-gray-500">🗺️ Map view (Leaflet integration)</span>
              </div>
            </div>

            <!-- Police Note (if any) -->
            <div v-if="announcement.police_note" class="border-t pt-6 mt-6">
              <h3 class="text-lg font-semibold mb-2 flex items-center gap-2">
                <span class="badge badge-police">👮 Official Police Note</span>
              </h3>
              <p class="text-gray-700 bg-blue-50 p-4 rounded-lg">{{ announcement.police_note }}</p>
            </div>
          </div>
        </div>

        <!-- Sidebar -->
        <div class="lg:col-span-1">
          <div class="card p-6 sticky top-24">
            <!-- Status -->
            <div class="mb-6">
              <h3 class="font-semibold mb-2">Status</h3>
              <span
                class="badge"
                :class="{
                  'badge-success': announcement.status === 'active',
                  'badge-warning': announcement.status === 'pending',
                  'badge-danger': announcement.status === 'retrieved'
                }"
              >
                {{ announcement.status }}
              </span>
            </div>

            <!-- Contact Info (masked) -->
            <div class="mb-6">
              <h3 class="font-semibold mb-3">Contact</h3>
              <div class="space-y-2 text-sm">
                <div v-if="announcement.contact_phone">
                  <span class="text-gray-600">Phone:</span>
                  <span class="ml-2 font-mono">{{ announcement.contact_phone }}</span>
                </div>
                <div v-if="announcement.contact_email">
                  <span class="text-gray-600">Email:</span>
                  <span class="ml-2 font-mono">{{ announcement.contact_email }}</span>
                </div>
              </div>
            </div>

            <!-- Contact Button -->
            <button
              v-if="authStore.isAuthenticated"
              @click="showContactForm = true"
              class="btn btn-primary w-full mb-3"
            >
              📧 {{ $t('announcement.contact_owner') }}
            </button>

            <!-- Promote Button (owner only) -->
            <button
              v-if="canEdit"
              @click="handlePromote"
              class="btn btn-outline w-full mb-3"
            >
              ⭐ {{ $t('announcement.promote') }}
            </button>

            <!-- Mark Retrieved (owner only) -->
            <button
              v-if="canEdit && announcement.status === 'active'"
              @click="handleMarkRetrieved"
              class="btn btn-secondary w-full"
            >
              ✅ {{ $t('announcement.mark_retrieved') }}
            </button>

            <!-- Metadata -->
            <div class="mt-6 pt-6 border-t text-xs text-gray-500">
              <div>Posted: {{ formatDate(announcement.created_at) }}</div>
              <div v-if="announcement.updated_at !== announcement.created_at">
                Updated: {{ formatDate(announcement.updated_at) }}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Contact Form Modal -->
      <div
        v-if="showContactForm"
        class="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4"
        @click.self="showContactForm = false"
      >
        <div class="bg-white rounded-xl p-8 max-w-md w-full">
          <h3 class="text-2xl font-bold mb-4">Contact Owner</h3>
          <form @submit.prevent="handleContact" class="space-y-4">
            <div>
              <label class="block text-sm font-medium mb-2">Your Name</label>
              <input v-model="contactForm.name" type="text" required class="input" />
            </div>
            <div>
              <label class="block text-sm font-medium mb-2">Your Email</label>
              <input v-model="contactForm.email" type="email" required class="input" />
            </div>
            <div>
              <label class="block text-sm font-medium mb-2">Message</label>
              <textarea v-model="contactForm.message" required rows="4" class="input"></textarea>
            </div>
            <div class="flex gap-3">
              <button type="submit" class="btn btn-primary flex-1">Send</button>
              <button type="button" @click="showContactForm = false" class="btn btn-secondary">Cancel</button>
            </div>
          </form>
        </div>
      </div>
    </div>

    <div v-else class="container-custom text-center py-20">
      <p class="text-gray-500">Announcement not found</p>
    </div>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { apiFetch } = useApi()
const authStore = useAuthStore()

const loading = ref(true)
const announcement = ref<any>(null)
const showContactForm = ref(false)

const contactForm = reactive({
  name: '',
  email: authStore.user?.email || '',
  message: '',
})

const isPromoted = computed(() => {
  if (!announcement.value?.promoted || !announcement.value?.promoted_until) {
    return false
  }
  return new Date(announcement.value.promoted_until) > new Date()
})

const canEdit = computed(() => {
  return authStore.user?.id === announcement.value?.user_id || authStore.isAdmin
})

const loadAnnouncement = async () => {
  loading.value = true
  try {
    const data = await apiFetch<any>(`/announcements/${route.params.id}`)
    announcement.value = data
  } catch (error) {
    console.error('Failed to load announcement:', error)
  } finally {
    loading.value = false
  }
}

const handleContact = async () => {
  try {
    await apiFetch(`/announcements/${route.params.id}/contact`, {
      method: 'POST',
      body: JSON.stringify(contactForm),
    })
    alert('Message sent successfully!')
    showContactForm.value = false
  } catch (error: any) {
    alert(error.message || 'Failed to send message')
  }
}

const handlePromote = async () => {
  const days = prompt('How many days to promote? (1-30)')
  if (!days) return

  try {
    await apiFetch(`/announcements/${route.params.id}/promote`, {
      method: 'POST',
      body: JSON.stringify({ days: parseInt(days) }),
    })
    alert('Announcement promoted successfully!')
    loadAnnouncement()
  } catch (error: any) {
    alert(error.message || 'Failed to promote')
  }
}

const handleMarkRetrieved = async () => {
  if (!confirm('Mark this item as retrieved?')) return

  try {
    await apiFetch(`/announcements/${route.params.id}/mark-retrieved`, {
      method: 'PUT',
    })
    alert('Marked as retrieved!')
    loadAnnouncement()
  } catch (error: any) {
    alert(error.message || 'Failed to update')
  }
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
}

onMounted(() => {
  loadAnnouncement()
})

useHead({
  title: announcement.value?.title || 'Announcement Details'
})
</script>
