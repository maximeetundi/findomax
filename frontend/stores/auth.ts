import { defineStore } from 'pinia'

interface User {
    id: number
    email: string
    role: string
    first_name?: string
    last_name?: string
    phone?: string
    preferred_language?: string
    is_active: boolean
    verified_by_admin: boolean
    created_at: string
}

interface AuthState {
    user: User | null
    accessToken: string | null
    refreshToken: string | null
}

export const useAuthStore = defineStore('auth', {
    state: (): AuthState => ({
        user: null,
        accessToken: null,
        refreshToken: null,
    }),

    getters: {
        isAuthenticated: (state) => !!state.accessToken,
        isAdmin: (state) => state.user?.role === 'admin',
        isPolice: (state) => state.user?.role === 'police',
        isPoliceVerified: (state) => state.user?.role === 'police' && state.user?.verified_by_admin,
    },

    actions: {
        setAuth(user: User, accessToken: string, refreshToken: string) {
            this.user = user
            this.accessToken = accessToken
            this.refreshToken = refreshToken

            // Store in localStorage for persistence
            if (process.client) {
                localStorage.setItem('accessToken', accessToken)
                localStorage.setItem('refreshToken', refreshToken)
                localStorage.setItem('user', JSON.stringify(user))
            }
        },

        loadFromStorage() {
            if (process.client) {
                const accessToken = localStorage.getItem('accessToken')
                const refreshToken = localStorage.getItem('refreshToken')
                const userStr = localStorage.getItem('user')

                if (accessToken && refreshToken && userStr) {
                    this.accessToken = accessToken
                    this.refreshToken = refreshToken
                    this.user = JSON.parse(userStr)
                }
            }
        },

        logout() {
            this.user = null
            this.accessToken = null
            this.refreshToken = null

            if (process.client) {
                localStorage.removeItem('accessToken')
                localStorage.removeItem('refreshToken')
                localStorage.removeItem('user')
            }
        },

        updateUser(user: Partial<User>) {
            if (this.user) {
                this.user = { ...this.user, ...user }
                if (process.client) {
                    localStorage.setItem('user', JSON.stringify(this.user))
                }
            }
        },
    },
})
