<script setup lang="ts">
definePageMeta({ middleware: 'auth' })

const auth = useAuthStore()
await navigateTo(auth.destination, { replace: true })
</script>

<template>
  <main class="grid min-h-[100dvh] place-items-center">
    <p class="text-sm text-muted-foreground">
      Menyiapkan ruang kerja...
    </p>
  </main>
</template>
