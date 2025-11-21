<template>
  <div class="min-h-screen flex items-center justify-center py-12 px-4 sm:px-6 lg:px-8 bg-gradient-to-br from-primary-50 to-secondary-50">
    <div class="max-w-md w-full">
      <div class="card p-8 animate-slide-up">
        <!-- Header -->
        <div class="text-center mb-8">
          <h1 class="text-4xl font-bold text-gradient mb-2">{{ $t('common.app_name') }}</h1>
          <h2 class="text-2xl font-semibold mb-2">{{ $t('auth.login_title') }}</h2>
          <p class="text-gray-600">{{ $t('auth.admin_police_login') }}</p>
        </div>

        <!-- Error Message -->
        <div v-if="error" class="mb-4 p-4 bg-red-50 border border-red-200 rounded-lg text-red-600">
          {{ error }}
        </div>

        <!-- Success Message -->
        <div v-if="success" class="mb-4 p-4 bg-green-50 border border-green-200 rounded-lg text-green-600">
          {{ success }}
        </div>

        <!-- Login Form -->
        <form v-if="!showOTPForm" @submit.prevent="handleLogin" class="space-y-6">
          <div>
            <label for="email" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('auth.email') }}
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
            <label for="password" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('auth.password') }}
            </label>
            <input
              id="password"
              v-model="form.password"
              type="password"
              required
              class="input"
              :class="{ 'input-error': error }"
            />
          </div>

          <div class="flex items-center justify-between">
            <div class="text-sm">
              <NuxtLink to="/auth/forgot-password" class="text-primary-600 hover:text-primary-500">
                {{ $t('auth.forgot_password') }}
              </NuxtLink>
            </div>
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="btn btn-primary w-full"
          >
            <span v-if="loading">{{ $t('common.loading') }}</span>
            <span v-else">{{ $t('common.login') }}</span>
          </button>

          <div class="text-center pt-4 border-t">
            <p class="text-sm text-gray-600">
              {{ $t('auth.no_account') }}
              <NuxtLink to="/auth/register" class="text-primary-600 hover:text-primary-500 font-medium">
                {{ $t('auth.register_link') }}
              </NuxtLink>
            </p>
          </div>

          <div class="text-center">
            <button
              type="button"
              @click="requestOTPFlow"
              class="text-sm text-primary-600 hover:text-primary-500 font-medium"
            >
              {{ $t('auth.admin_police_login') }}
            </button>
          </div>
        </form>

        <!-- OTP Request Form -->
        <form v-else-if="!otpSent" @submit.prevent="handleRequestOTP" class="space-y-6">
          <div>
            <label for="otp-email" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('auth.email') }}
            </label>
            <input
              id="otp-email"
              v-model="otpForm.email"
              type="email"
              required
              class="input"
            />
          </div>

          <div>
            <label for="role" class="block text-sm font-medium text-gray-700 mb-2">
              Role
            </label>
            <select id="role" v-model="otpForm.role" class="input" required>
              <option value="admin">Admin</option>
              <option value="police">Police</option>
            </select>
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="btn btn-primary w-full"
          >
            <span v-if="loading">{{ $t('common.loading') }}</span>
            <span v-else>{{ $t('auth.verify') }}</span>
          </button>

          <button
            type="button"
            @click="showOTPForm = false"
            class="btn btn-secondary w-full"
          >
            {{ $t('common.cancel') }}
          </button>
        </form>

        <!-- OTP Verification Form -->
        <form v-else @submit.prevent="handleVerifyOTP" class="space-y-6">
          <div class="text-center mb-6">
            <p class="text-sm text-gray-600">{{ $t('auth.otp_subtitle') }}</p>
            <p class="font-semibold">{{ otpForm.email }}</p>
          </div>

          <div>
            <label for="otp-code" class="block text-sm font-medium text-gray-700 mb-2">
              {{ $t('auth.otp_code') }}
            </label>
            <input
              id="otp-code"
              v-model="otpForm.code"
              type="text"
              maxlength="6"
              pattern="[0-9]{6}"
              required
              class="input text-center text-2xl tracking-widest"
              placeholder="000000"
            />
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="btn btn-primary w-full"
          >
            <span v-if="loading">{{ $t('common.loading') }}</span>
            <span v-else>{{ $t('auth.verify') }}</span>
          </button>

          <button
            type="button"
            @click="handleRequestOTP"
            :disabled="loading"
            class="btn btn-secondary w-full text-sm"
          >
            {{ $t('auth.resend_otp') }}
          </button>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
const { login, requestOTP, verifyOTP } = useAuth()
const router = useRouter()

const loading = ref(false)
const error = ref('')
const success = ref('')
const showOTPForm = ref(false)
const otpSent = ref(false)

const form = reactive({
  email: '',
  password: '',
})

const otpForm = reactive({
  email: '',
  role: 'admin' as 'admin' | 'police',
  code: '',
})

const handleLogin = async () => {
  loading.value = true
  error.value = ''
  
  try {
    await login(form.email, form.password)
    router.push('/dashboard')
  } catch (e: any) {
    error.value = e.message || 'Login failed'
  } finally {
    loading.value = false
  }
}

const requestOTPFlow = () => {
  showOTPForm.value = true
  otpSent.value = false
  error.value = ''
}

const handleRequestOTP = async () => {
  loading.value = true
  error.value = ''
  success.value = ''
  
  try {
    await requestOTP(otpForm.email, otpForm.role)
    otpSent.value = true
    success.value = 'OTP sent to your email!'
  } catch (e: any) {
    error.value = e.message || 'Failed to send OTP'
  } finally {
    loading.value = false
  }
}

const handleVerifyOTP = async () => {
  loading.value = true
  error.value = ''
  
  try {
    await verifyOTP(otpForm.email, otpForm.code)
    router.push('/dashboard')
  } catch (e: any) {
    error.value = e.message || 'Invalid OTP code'
  } finally {
    loading.value = false
  }
}

useHead({
  title: 'Login - Findomax'
})
</script>
