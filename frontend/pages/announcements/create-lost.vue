<template>
  <div class="min-h-screen flex items-center justify-center py-12 px-4 bg-gradient-to-br from-primary-50 to-secondary-50">
    <div class="max-w-3xl w-full">
      <div class="card p-8 animate-slide-up">
        <!-- Header -->
        <div class="mb-8">
          <h1 class="text-3xl font-bold mb-2">
            {{ isLost ? '❌ ' + $t('announcement.create_lost') : '✅ ' + $t('announcement.create_found') }}
          </h1>
          <p class="text-gray-600">Fill in the details to help reunite with your item</p>
        </div>

        <!-- Error Message -->
        <div v-if="error" class="mb-4 p-4 bg-red-50 border border-red-200 rounded-lg text-red-600">
          {{ error }}
        </div>

        <!-- Success Message -->
        <div v-if="success" class="mb-4 p-4 bg-green-50 border border-green-200 rounded-lg text-green-600">
          {{ success }}
        </div>

        <!-- Form -->
        <form @submit.prevent="handleSubmit" class="space-y-6">
          <!-- Title -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('announcement.title') }} *
            </label>
            <input
              v-model="form.title"
              type="text"
              required
              class="input"
              placeholder="e.g., Black iPhone 14 Pro"
            />
          </div>

          <!-- Description -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('announcement.description') }} *
            </label>
            <textarea
              v-model="form.description"
              required
              rows="4"
              class="input"
              placeholder="Provide detailed description..."
            ></textarea>
          </div>

          <!-- Category -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('announcement.category') }} *
            </label>
            <select v-model="form.category" required class="input">
              <option value="">Select category</option>
              <option v-for="cat in categories" :key="cat" :value="cat">
                {{ $t(`categories.${cat}`) }}
              </option>
            </select>
          </div>

          <!-- Location -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('announcement.country') }} *
              </label>
              <input
                v-model="form.country"
                type="text"
                required
                class="input"
                placeholder="France"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('announcement.city') }} *
              </label>
              <input
                v-model="form.city"
                type="text"
                required
                class="input"
                placeholder="Paris"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('announcement.neighborhood') }}
              </label>
              <input
                v-model="form.neighborhood"
                type="text"
                class="input"
                placeholder="16th arrondissement"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('announcement.address') }}
              </label>
              <input
                v-model="form.address"
                type="text"
                class="input"
                placeholder="Near Eiffel Tower"
              />
            </div>
          </div>

          <!-- Coordinates (can be improved with map picker) -->
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Latitude *
              </label>
              <input
                v-model.number="form.latitude"
                type="number"
                step="0.000001"
                required
                class="input"
                placeholder="48.8566"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Longitude *
              </label>
              <input
                v-model.number="form.longitude"
                type="number"
                step="0.000001"
                required
                class="input"
                placeholder="2.3522"
              />
            </div>
          </div>

          <!-- Date -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('announcement.date_lost_found') }}
            </label>
            <input
              v-model="form.lost_found_date"
              type="datetime-local"
              class="input"
            />
          </div>

          <!-- Contact Info -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('announcement.contact_phone') }}
              </label>
              <input
                v-model="form.contact_phone"
                type="tel"
                class="input"
                placeholder="+33612345678"
              />
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('announcement.contact_email') }}
              </label>
              <input
                v-model="form.contact_email"
                type="email"
                class="input"
                placeholder="your@email.com"
              />
            </div>
          </div>

          <!-- Images -->
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('announcement.images') }}
            </label>
            <input
              type="file"
              accept="image/*"
              multiple
              @change="handleFileSelect"
              class="input"
            />
            <p class="text-sm text-gray-500 mt-1">Upload up to 5 images</p>
            
            <!-- Image Previews -->
            <div v-if="form.images.length" class="mt-4 grid grid-cols-3 gap-4">
              <div v-for="(img, idx) in form.images" :key="idx" class="relative">
                <img :src="img" class="w-full h-24 object-cover rounded-lg" />
                <button
                  type="button"
                  @click="removeImage(idx)"
                  class="absolute top-1 right-1 bg-red-500 text-white rounded-full w-6 h-6 text-xs"
                >
                  ✕
                </button>
              </div>
            </div>
          </div>

          <!-- Actions -->
          <div class="flex gap-4 pt-4">
            <button
              type="submit"
              :disabled="loading || uploading"
              class="btn btn-primary flex-1"
            >
              <span v-if="loading || uploading">{{ uploading ? 'Uploading...' : $t('common.loading') }}</span>
              <span v-else>{{ $t('common.submit') }}</span>
            </button>
            
            <NuxtLink to="/" class="btn btn-secondary">
              {{ $t('common.cancel') }}
            </NuxtLink>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const route = useRoute()
const router = useRouter()
const { apiFetch } = useApi()
const { uploadMultipleFiles } = useUpload()

const isLost = route.path.includes('lost')

const categories = ['electronics', 'documents', 'pets', 'jewelry', 'clothing', 'bags', 'keys', 'other']

const loading = ref(false)
const uploading = ref(false)
const error = ref('')
const success = ref('')

const form = reactive({
  type: isLost ? 'lost' : 'found',
  title: '',
  description: '',
  category: '',
  country: '',
  city: '',
  neighborhood: '',
  address: '',
  latitude: 0,
  longitude: 0,
  lost_found_date: '',
  contact_phone: '',
  contact_email: '',
  images: [] as string[],
})

const selectedFiles = ref<File[]>([])

const handleFileSelect = (event: Event) => {
  const target = event.target as HTMLInputElement
  if (target.files) {
    selectedFiles.value = Array.from(target.files).slice(0, 5)
  }
}

const removeImage = (index: number) => {
  form.images.splice(index, 1)
  selectedFiles.value.splice(index, 1)
}

const handleSubmit = async () => {
  error.value = ''
  success.value = ''
  loading.value = true

  try {
    // Upload images first if any selected
    if (selectedFiles.value.length > 0) {
      uploading.value = true
      form.images = await uploadMultipleFiles(selectedFiles.value, 'images')
      uploading.value = false
    }

    // Create announcement
    const response = await apiFetch<any>('/announcements', {
      method: 'POST',
      body: JSON.stringify(form),
    })

    success.value = 'Announcement created successfully!'
    
    // Redirect to announcement detail after 1 second
    setTimeout(() => {
      router.push(`/announcements/${response.announcement.id}`)
    }, 1000)
  } catch (e: any) {
    error.value = e.message || 'Failed to create announcement'
  } finally {
    loading.value = false
  }
}

useHead({
  title: `Create ${isLost ? 'Lost' : 'Found'} Item - Findomax`
})
</script>
