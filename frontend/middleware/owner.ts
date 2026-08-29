export default defineNuxtRouteMiddleware(async () => {
  const auth = useAuthStore()
  if (!await auth.restore()) {
    return navigateTo('/login')
  }
  if (!auth.hasAnyRole('admin', 'owner')) {
    return navigateTo('/pos')
  }
})
