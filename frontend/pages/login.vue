<script setup lang="ts">
import {
  PhCheckCircle,
  PhCircleNotch,
  PhCoffee,
  PhEye,
  PhEyeSlash,
  PhShieldCheck,
} from '@phosphor-icons/vue'

definePageMeta({ middleware: 'guest' })

const auth = useAuthStore()
const username = ref('')
const password = ref('')
const showPassword = ref(false)
const errorMessage = ref('')

async function submitLogin(): Promise<void> {
  errorMessage.value = ''
  if (!username.value.trim() || !password.value) {
    errorMessage.value = 'Username dan kata sandi wajib diisi.'
    return
  }

  try {
    await auth.login(username.value, password.value)
    await navigateTo('/', { replace: true })
  }
  catch (error) {
    errorMessage.value = error instanceof Error
      ? error.message
      : 'Login gagal. Coba lagi.'
  }
}

useSeoMeta({
  title: 'Masuk | KopiCok POS',
  description: 'Masuk ke sistem kasir KopiCok.',
})
</script>

<template>
  <main class="grid min-h-[100dvh] bg-card md:grid-cols-[minmax(20rem,0.82fr)_minmax(28rem,1.18fr)]">
    <section class="hidden min-h-[100dvh] flex-col justify-between border-r border-border bg-[#f0eee8] p-10 md:flex lg:p-14">
      <div class="flex items-center gap-3">
        <span class="grid size-11 place-items-center rounded-lg bg-primary text-primary-foreground">
          <PhCoffee :size="24" weight="fill" />
        </span>
        <div>
          <p class="text-lg font-semibold tracking-[-0.035em]">KopiCok</p>
          <p class="text-xs text-muted-foreground">Point of Sale</p>
        </div>
      </div>

      <div class="max-w-md">
        <p class="text-sm font-medium text-accent-foreground">Ruang kerja operasional</p>
        <h1 class="mt-4 text-4xl font-semibold leading-[1.08] tracking-[-0.045em] lg:text-5xl">
          Pesanan rapi, pelayanan tetap mengalir.
        </h1>
        <p class="mt-5 max-w-sm text-base leading-7 text-muted-foreground">
          Satu layar untuk memilih menu, mengelola keranjang, dan menyelesaikan pembayaran.
        </p>
      </div>

      <div class="space-y-3 text-sm text-muted-foreground">
        <p class="flex items-center gap-2.5">
          <PhCheckCircle :size="18" class="text-accent-foreground" weight="fill" />
          Total dihitung langsung dari data produk
        </p>
        <p class="flex items-center gap-2.5">
          <PhShieldCheck :size="18" class="text-accent-foreground" weight="fill" />
          Akses dipisahkan untuk Admin dan Kasir
        </p>
      </div>
    </section>

    <section class="flex min-h-[100dvh] items-center justify-center px-5 py-10 sm:px-8 lg:px-16">
      <div class="w-full max-w-sm">
        <div class="mb-10 flex items-center gap-3 md:hidden">
          <span class="grid size-10 place-items-center rounded-lg bg-primary text-primary-foreground">
            <PhCoffee :size="22" weight="fill" />
          </span>
          <p class="font-semibold tracking-[-0.025em]">KopiCok POS</p>
        </div>

        <div>
          <h2 class="text-3xl font-semibold tracking-[-0.04em]">Masuk ke akun</h2>
          <p class="mt-2 text-sm leading-6 text-muted-foreground">
            Gunakan akun yang diberikan oleh Admin.
          </p>
        </div>

        <form class="mt-8 space-y-5" novalidate @submit.prevent="submitLogin">
          <div class="space-y-2">
            <label for="username" class="text-sm font-medium">Username</label>
            <UiInput
              id="username"
              v-model="username"
              name="username"
              autocomplete="username"
              autocapitalize="none"
              :spellcheck="false"
              maxlength="50"
              placeholder="contoh: kasir.pagi"
              :aria-invalid="Boolean(errorMessage)"
              :aria-describedby="errorMessage ? 'login-error' : undefined"
              :disabled="auth.isSubmitting"
              autofocus
            />
          </div>

          <div class="space-y-2">
            <label for="password" class="text-sm font-medium">Kata sandi</label>
            <div class="relative">
              <UiInput
                id="password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                name="password"
                autocomplete="current-password"
                maxlength="72"
                placeholder="Masukkan kata sandi"
                class="pr-12"
                :aria-invalid="Boolean(errorMessage)"
                :aria-describedby="errorMessage ? 'login-error' : undefined"
                :disabled="auth.isSubmitting"
              />
              <button
                type="button"
                class="absolute right-1 top-1 grid size-9 place-items-center rounded-md text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/20"
                :aria-label="showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'"
                @click="showPassword = !showPassword"
              >
                <PhEyeSlash v-if="showPassword" :size="19" />
                <PhEye v-else :size="19" />
              </button>
            </div>
          </div>

          <div
            v-if="errorMessage"
            id="login-error"
            role="alert"
            class="rounded-lg border border-destructive/25 bg-destructive/6 px-3.5 py-3 text-sm leading-5 text-destructive"
          >
            {{ errorMessage }}
          </div>

          <UiButton type="submit" size="lg" class="w-full" :disabled="auth.isSubmitting">
            <PhCircleNotch v-if="auth.isSubmitting" :size="19" class="animate-spin" />
            {{ auth.isSubmitting ? 'Memeriksa akun...' : 'Masuk' }}
          </UiButton>
        </form>

        <p class="mt-8 text-center text-xs leading-5 text-muted-foreground">
          Hubungi Admin jika akun tidak dapat digunakan.
        </p>
      </div>
    </section>
  </main>
</template>
