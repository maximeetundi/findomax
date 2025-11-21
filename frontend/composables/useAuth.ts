import { useAuthStore } from '~/stores/auth'

export const useAuth = () => {
    const { apiFetch } = useApi()
    const authStore = useAuthStore()
    const router = useRouter()

    const register = async (data: {
        email: string
        password: string
        first_name?: string
        last_name?: string
        phone?: string
        preferred_language?: string
    }) => {
        const response = await apiFetch<{
            user: any
            access_token: string
            refresh_token: string
        }>('/auth/register', {
            method: 'POST',
            body: JSON.stringify(data),
        })

        authStore.setAuth(response.user, response.access_token, response.refresh_token)
        return response
    }

    const login = async (email: string, password: string) => {
        const response = await apiFetch<{
            user: any
            access_token: string
            refresh_token: string
        }>('/auth/login', {
            method: 'POST',
            body: JSON.stringify({ email, password }),
        })

        authStore.setAuth(response.user, response.access_token, response.refresh_token)
        return response
    }

    const requestOTP = async (email: string, role: 'admin' | 'police') => {
        return await apiFetch<{ message: string }>('/auth/request-otp', {
            method: 'POST',
            body: JSON.stringify({ email, role }),
        })
    }

    const verifyOTP = async (email: string, code: string) => {
        const response = await apiFetch<{
            user: any
            access_token: string
            refresh_token: string
        }>('/auth/verify-otp', {
            method: 'POST',
            body: JSON.stringify({ email, code }),
        })

        authStore.setAuth(response.user, response.access_token, response.refresh_token)
        return response
    }

    const logout = () => {
        authStore.logout()
        router.push('/')
    }

    const passwordResetRequest = async (email: string) => {
        return await apiFetch<{ message: string }>('/auth/password-reset-request', {
            method: 'POST',
            body: JSON.stringify({ email }),
        })
    }

    const passwordReset = async (token: string, new_password: string) => {
        return await apiFetch<{ message: string }>('/auth/password-reset', {
            method: 'POST',
            body: JSON.stringify({ token, new_password }),
        })
    }

    return {
        register,
        login,
        requestOTP,
        verifyOTP,
        logout,
        passwordResetRequest,
        passwordReset,
    }
}
