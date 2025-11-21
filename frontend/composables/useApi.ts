import { useAuthStore } from '~/stores/auth'

interface FetchOptions extends RequestInit {
    params?: Record<string, any>
}

export const useApi = () => {
    const config = useRuntimeConfig()
    const authStore = useAuthStore()
    const router = useRouter()

    const apiBase = config.public.apiBase

    const apiFetch = async <T>(endpoint: string, options: FetchOptions = {}): Promise<T> => {
        const { params, ...fetchOptions } = options

        // Build URL with query parameters
        let url = `${apiBase}${endpoint}`
        if (params) {
            const queryString = new URLSearchParams(params).toString()
            url += `?${queryString}`
        }

        // Add authorization header if token exists
        const headers: HeadersInit = {
            'Content-Type': 'application/json',
            ...fetchOptions.headers,
        }

        if (authStore.accessToken) {
            headers['Authorization'] = `Bearer ${authStore.accessToken}`
        }

        try {
            const response = await fetch(url, {
                ...fetchOptions,
                headers,
            })

            // Handle unauthorized - try to refresh token
            if (response.status === 401 && authStore.refreshToken) {
                const refreshed = await refreshAccessToken()
                if (refreshed) {
                    // Retry the original request
                    headers['Authorization'] = `Bearer ${authStore.accessToken}`
                    const retryResponse = await fetch(url, {
                        ...fetchOptions,
                        headers,
                    })

                    if (!retryResponse.ok) {
                        throw new Error(`HTTP error! status: ${retryResponse.status}`)
                    }

                    return await retryResponse.json()
                } else {
                    // Refresh failed, logout and redirect
                    authStore.logout()
                    router.push('/auth/login')
                    throw new Error('Session expired')
                }
            }

            if (!response.ok) {
                const error = await response.json().catch(() => ({ error: 'An error occurred' }))
                throw new Error(error.error || `HTTP error! status: ${response.status}`)
            }

            return await response.json()
        } catch (error: any) {
            console.error('API Error:', error)
            throw error
        }
    }

    const refreshAccessToken = async (): Promise<boolean> => {
        try {
            const response = await fetch(`${apiBase}/auth/refresh`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    refresh_token: authStore.refreshToken,
                }),
            })

            if (response.ok) {
                const data = await response.json()
                authStore.accessToken = data.access_token
                if (process.client) {
                    localStorage.setItem('accessToken', data.access_token)
                }
                return true
            }

            return false
        } catch (error) {
            console.error('Token refresh error:', error)
            return false
        }
    }

    return {
        apiFetch,
    }
}
