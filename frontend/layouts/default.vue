<template>
  <div class="min-h-screen bg-gray-50">
    <!-- Navigation -->
    <nav class="bg-white shadow-sm sticky top-0 z-50">
      <div class="container-custom">
        <div class="flex items-center justify-between h-16">
          <!-- Logo -->
          <NuxtLink to="/" class="flex items-center gap-2">
            <span class="text-3xl">🔍</span>
            <span class="text-2xl font-bold text-gradient">Findomax</span>
          </NuxtLink>

          <!-- Desktop Navigation -->
          <div class="hidden md:flex items-center gap-6">
            <NuxtLink to="/" class="nav-link">
              {{ $t('nav.home') }}
            </NuxtLink>
            <NuxtLink to="/announcements/create-lost" class="nav-link">
              {{ $t('nav.post_lost') }}
            </NuxtLink>
            <NuxtLink to="/announcements/create-found" class="nav-link">
              {{ $t('nav.post_found') }}
            </NuxtLink>
            
            <!-- Auth Links -->
            <template v-if="authStore.isAuthenticated">
              <NuxtLink to="/dashboard" class="nav-link">
                {{ $t('nav.dashboard') }}
              </NuxtLink>
              <NuxtLink v-if="authStore.isPolice || authStore.isAdmin" to="/police/dashboard" class="nav-link">
                {{ $t('nav.police_dashboard') }}
              </NuxtLink>
              <button @click="handleLogout" class="btn btn-secondary">
                {{ $t('common.logout') }}
              </button>
            </template>
            <template v-else>
              <NuxtLink to="/auth/login" class="btn btn-outline">
                {{ $t('common.login') }}
              </NuxtLink>
              <NuxtLink to="/auth/register" class="btn btn-primary">
                {{ $t('common.register') }}
              </NuxtLink>
            </template>
          </div>

          <!-- Mobile Menu Button -->
          <button @click="mobileMenuOpen = !mobileMenuOpen" class="md:hidden p-2">
            <span class="text-2xl">☰</span>
          </button>
        </div>

        <!-- Mobile Menu -->
        <div v-if="mobileMenuOpen" class="md:hidden py-4 border-t">
          <div class="flex flex-col gap-2">
            <NuxtLink to="/" class="nav-link-mobile" @click="mobileMenuOpen = false">
              {{ $t('nav.home') }}
            </NuxtLink>
            <NuxtLink to="/announcements/create-lost" class="nav-link-mobile" @click="mobileMenuOpen = false">
              {{ $t('nav.post_lost') }}
            </NuxtLink>
            <NuxtLink to="/announcements/create-found" class="nav-link-mobile" @click="mobileMenuOpen = false">
              {{ $t('nav.post_found') }}
            </NuxtLink>
            
            <template v-if="authStore.isAuthenticated">
              <NuxtLink to="/dashboard" class="nav-link-mobile" @click="mobileMenuOpen = false">
                {{ $t('nav.dashboard') }}
              </NuxtLink>
              <button @click="handleLogout" class="btn btn-secondary w-full">
                {{ $t('common.logout') }}
              </button>
            </template>
            <template v-else>
              <NuxtLink to="/auth/login" class="btn btn-outline w-full" @click="mobileMenuOpen = false">
                {{ $t('common.login') }}
              </NuxtLink>
              <NuxtLink to="/auth/register" class="btn btn-primary w-full" @click="mobileMenuOpen = false">
                {{ $t('common.register') }}
              </NuxtLink>
            </template>
          </div>
        </div>
      </div>
    </nav>

    <!-- Page Content -->
    <main>
      <slot />
    </main>

    <!-- Footer -->
    <footer class="bg-gray-900 text-white py-12 mt-20">
      <div class="container-custom">
        <div class="grid grid-cols-1 md:grid-cols-3 gap-8">
          <div>
            <h3 class="text-2xl font-bold mb-4">🔍 Findomax</h3>
            <p class="text-gray-400">
              {{ $t('home.hero_subtitle') }}
            </p>
          </div>
          <div>
            <h4 class="font-semibold mb-4">Quick Links</h4>
            <ul class="space-y-2 text-gray-400">
              <li><NuxtLink to="/" class="hover:text-white">{{ $t('nav.home') }}</NuxtLink></li>
              <li><NuxtLink to="/announcements/create-lost" class="hover:text-white">{{ $t('nav.post_lost') }}</NuxtLink></li>
              <li><NuxtLink to="/announcements/create-found" class="hover:text-white">{{ $t('nav.post_found') }}</NuxtLink></li>
            </ul>
          </div>
          <div>
            <h4 class="font-semibold mb-4">{{ $t('common.language') }}</h4>
            <div class="flex gap-2">
              <button @click="setLocale('fr')" class="px-4 py-2 rounded bg-gray-800 hover:bg-gray-700">
                🇫🇷 Français
              </button>
              <button @click="setLocale('en')" class="px-4 py-2 rounded bg-gray-800 hover:bg-gray-700">
                🇬🇧 English
              </button>
            </div>
          </div>
        </div>
        <div class="border-t border-gray-800 mt-8 pt-8 text-center text-gray-500">
          <p>&copy; {{ new Date().getFullYear() }} Findomax. All rights reserved.</p>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
const authStore = useAuthStore()
const { logout } = useAuth()
const { locale, setLocale } = useI18n()

const mobileMenuOpen = ref(false)

const handleLogout = () => {
  logout()
  mobileMenuOpen.value = false
}

// Load auth from storage on mount
onMounted(() => {
  authStore.loadFromStorage()
})
</script>

<style scoped>
.nav-link {
  @apply text-gray-700 hover:text-primary-600 font-medium transition-colors;
}

.nav-link-mobile {
  @apply block px-4 py-2 text-gray-700 hover:bg-gray-100 rounded-lg font-medium transition-colors;
}
</style>
