export default defineNuxtRouteMiddleware(async () => {
  const auth = useAuthStore()
  if (!await auth.restore()) {
    return navigateTo('/login')
  }
})
