<template>
  <div class="min-h-screen flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8 bg-gradient-to-br from-primary-50 to-secondary-50">
    <div class="max-w-md w-full">
      <div class="card p-8 animate-slide-up">
        <!-- Header -->
        <div class="text-center mb-8">
          <h1 class="text-4xl font-bold text-gradient mb-2">{{ $t('common.app_name') }}</h1>
          <h2 class="text-2xl font-semibold mb-2">{{ $t('auth.register_title') }}</h2>
        </div>

        <!-- Error Message -->
        <div v-if="error" class="mb-4 p-4 bg-red-50 border border-red-200 rounded-lg text-red-600">
          {{ error }}
        </div>

        <!-- Register Form -->
        <form @submit.prevent="handleRegister" class="space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <div>
              <label for="first_name" class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('auth.first_name') }}
              </label>
              <input
                id="first_name"
                v-model="form.first_name"
                type="text"
                class="input"
              />
            </div>

            <div>
              <label for="last_name" class="block text-sm font-medium text-gray-700 mb-2">
                {{ $t('auth.last_name') }}
              </label>
              <input
                id="last_name"
                v-model="form.last_name"
                type="text"
                class="input"
              />
            </div>
          </div>

          <div>
            <label for="email" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('auth.email') }} *
            </label>
            <input
              id="email"
              v-model="form.email"
              type="email"
              required
              class="input"
              :class="{ 'input-error': error }"
            />
          </div>

          <div>
            <label for="phone" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('auth.phone') }}
            </label>
            <input
              id="phone"
              v-model="form.phone"
              type="tel"
              class="input"
            />
          </div>

          <div>
            <label for="password" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('auth.password') }} * (min. 8 characters)
            </label>
            <input
              id="password"
              v-model="form.password"
              type="password"
              required
              minlength="8"
              class="input"
              :class="{ 'input-error': error }"
            />
          </div>

          <div>
            <label for="confirm_password" class="block text-sm font-medium text-gray-700 mb-2">
              Confirm Password *
            </label>
            <input
              id="confirm_password"
              v-model="form.confirm_password"
              type="password"
              required
              class="input"
              :class="{ 'input-error': error }"
            />
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="btn btn-primary w-full mt-6"
          >
            <span v-if="loading">{{ $t('common.loading') }}</span>
            <span v-else>{{ $t('common.register') }}</span>
          </button>

          <div class="text-center pt-4 border-t">
            <p class="text-sm text-gray-600">
              {{ $t('auth.have_account') }}
              <NuxtLink to="/auth/login" class="text-primary-600 hover:text-primary-500 font-medium">
                {{ $t('auth.login_link') }}
              </NuxtLink>
            </p>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const { register } = useAuth()
const router = useRouter()
const { locale } = useI18n()

const loading = ref(false)
const error = ref('')

const form = reactive({
  email: '',
  password: '',
  confirm_password: '',
  first_name: '',
  last_name: '',
  phone: '',
  preferred_language: locale.value,
})

const handleRegister = async () => {
  error.value = ''
  
  if (form.password !== form.confirm_password) {
    error.value = 'Passwords do not match'
    return
  }
  
  loading.value = true
  
  try {
    await register({
      email: form.email,
      password: form.password,
      first_name: form.first_name,
      last_name: form.last_name,
      phone: form.phone,
      preferred_language: form.preferred_language,
    })
    router.push('/dashboard')
  } catch (e: any) {
    error.value = e.message || 'Registration failed'
  } finally {
    loading.value = false
  }
}

useHead({
  title: 'Register - Findomax'
})
</script>
