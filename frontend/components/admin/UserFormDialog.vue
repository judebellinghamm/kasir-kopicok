<script setup lang="ts">
import { PhCircleNotch, PhEye, PhEyeSlash, PhUserPlus, PhX } from '@phosphor-icons/vue'
import type { CashierInput, ManagedCashier, UserStatus } from '~/types/api'

const props = defineProps<{
  open: boolean
  user: ManagedCashier | null
  submitting: boolean
  serverError: string
}>()

const emit = defineEmits<{
  close: []
  submit: [input: CashierInput]
}>()

const dialog = ref<HTMLElement | null>(null)
const name = ref('')
const loginIdentifier = ref('')
const password = ref('')
const passwordConfirmation = ref('')
const status = ref<UserStatus>('active')
const showPassword = ref(false)
const validationError = ref('')
let previouslyFocused: HTMLElement | null = null

const title = computed(() => props.user ? 'Edit akun kasir' : 'Tambah akun kasir')
const description = computed(() => props.user
  ? 'Perbarui identitas, akses, atau kata sandi akun ini.'
  : 'Buat kredensial baru untuk anggota tim kasir.')

watch(
  [() => props.open, () => props.user],
  async ([open]) => {
    if (!import.meta.client) return
    document.body.style.overflow = open ? 'hidden' : ''

    if (!open) {
      previouslyFocused?.focus()
      previouslyFocused = null
      return
    }

    previouslyFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null
    name.value = props.user?.name ?? ''
    loginIdentifier.value = props.user?.username || props.user?.login_identifier || ''
    password.value = ''
    passwordConfirmation.value = ''
    status.value = props.user?.status ?? 'active'
    showPassword.value = false
    validationError.value = ''
    await nextTick()
    dialog.value?.querySelector<HTMLInputElement>('input[name="name"]')?.focus()
  },
)

onMounted(() => window.addEventListener('keydown', handleKeydown))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  document.body.style.overflow = ''
})

function handleKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && props.open && !props.submitting) {
    emit('close')
  }
}

function submitForm(): void {
  validationError.value = ''
  const normalizedName = name.value.trim()
  const normalizedIdentifier = loginIdentifier.value.trim()
  const passwordBytes = new TextEncoder().encode(password.value).length

  if (!normalizedName) {
    validationError.value = 'Nama kasir wajib diisi.'
    return
  }
  if (normalizedName.length > 100) {
    validationError.value = 'Nama kasir maksimal 100 karakter.'
    return
  }
  if (!normalizedIdentifier) {
    validationError.value = 'Username wajib diisi.'
    return
  }
  if (normalizedIdentifier.length > 50) {
    validationError.value = 'Username maksimal 50 karakter.'
    return
  }
  if (!props.user && !password.value) {
    validationError.value = 'Kata sandi wajib diisi untuk akun baru.'
    return
  }
  if (password.value && password.value.length < 8) {
    validationError.value = 'Kata sandi minimal 8 karakter.'
    return
  }
  if (passwordBytes > 72) {
    validationError.value = 'Kata sandi maksimal 72 byte.'
    return
  }
  if (password.value !== passwordConfirmation.value) {
    validationError.value = 'Konfirmasi kata sandi belum cocok.'
    return
  }

  emit('submit', {
    name: normalizedName,
    login_identifier: normalizedIdentifier,
    password: password.value || undefined,
    status: status.value,
  })
}
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-150"
      enter-from-class="opacity-0"
      leave-active-class="transition-opacity duration-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open"
        class="fixed inset-0 z-50 grid items-end bg-black/35 sm:place-items-center sm:p-5"
        @mousedown.self="!submitting && emit('close')"
      >
        <section
          ref="dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="user-form-title"
          aria-describedby="user-form-description"
          tabindex="-1"
          class="max-h-[96dvh] w-full overflow-y-auto rounded-t-xl border border-border bg-card sm:max-w-xl sm:rounded-xl"
        >
          <header class="flex items-start justify-between border-b border-border px-5 py-5 sm:px-6">
            <div class="min-w-0">
              <h2 id="user-form-title" class="text-xl font-semibold tracking-[-0.03em]">{{ title }}</h2>
              <p id="user-form-description" class="mt-1 text-sm leading-6 text-muted-foreground">{{ description }}</p>
            </div>
            <UiButton
              variant="ghost"
              size="icon-sm"
              aria-label="Tutup form akun kasir"
              :disabled="submitting"
              @click="emit('close')"
            >
              <PhX :size="19" />
            </UiButton>
          </header>

          <form class="space-y-5 px-5 py-5 sm:px-6" @submit.prevent="submitForm">
            <div class="grid gap-5 sm:grid-cols-2">
              <label class="space-y-2 text-sm font-medium">
                <span>Nama kasir</span>
                <UiInput
                  v-model="name"
                  name="name"
                  autocomplete="name"
                  maxlength="100"
                  placeholder="Contoh: Dinda Putri"
                  :disabled="submitting"
                />
              </label>

              <label class="space-y-2 text-sm font-medium">
                <span>Username</span>
                <UiInput
                  v-model="loginIdentifier"
                  name="username"
                  autocomplete="username"
                  autocapitalize="none"
                  spellcheck="false"
                  maxlength="50"
                  placeholder="Contoh: dinda.kasir"
                  :disabled="submitting"
                />
              </label>
            </div>

            <div class="grid gap-5 sm:grid-cols-2">
              <label class="space-y-2 text-sm font-medium">
                <span>Kata sandi {{ user ? '(opsional)' : '' }}</span>
                <span class="relative block">
                  <UiInput
                    v-model="password"
                    :type="showPassword ? 'text' : 'password'"
                    name="new-password"
                    autocomplete="new-password"
                    placeholder="Minimal 8 karakter"
                    class="pr-11"
                    :disabled="submitting"
                  />
                  <button
                    type="button"
                    class="absolute right-1 top-1 grid size-9 place-items-center rounded-md text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/20"
                    :aria-label="showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'"
                    :disabled="submitting"
                    @click="showPassword = !showPassword"
                  >
                    <PhEyeSlash v-if="showPassword" :size="18" />
                    <PhEye v-else :size="18" />
                  </button>
                </span>
                <span v-if="user" class="block text-xs font-normal leading-5 text-muted-foreground">
                  Kosongkan bila kata sandi tidak perlu diubah.
                </span>
              </label>

              <label class="space-y-2 text-sm font-medium">
                <span>Konfirmasi kata sandi</span>
                <UiInput
                  v-model="passwordConfirmation"
                  :type="showPassword ? 'text' : 'password'"
                  name="confirm-password"
                  autocomplete="new-password"
                  placeholder="Ulangi kata sandi"
                  :disabled="submitting"
                />
              </label>
            </div>

            <label class="block space-y-2 text-sm font-medium">
              <span>Status akun</span>
              <select
                v-model="status"
                name="status"
                class="h-11 w-full rounded-lg border border-input bg-card px-3.5 text-sm text-foreground transition-colors focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/15 disabled:bg-muted disabled:opacity-60"
                :disabled="submitting"
              >
                <option value="active">Aktif — dapat masuk ke kasir</option>
                <option value="inactive">Nonaktif — akses masuk dihentikan</option>
              </select>
            </label>

            <p
              v-if="validationError || serverError"
              role="alert"
              class="rounded-lg border border-destructive/20 bg-destructive/8 px-3.5 py-3 text-sm text-destructive"
            >
              {{ validationError || serverError }}
            </p>

            <div class="flex flex-col-reverse gap-2 border-t border-border pt-5 sm:flex-row sm:justify-end">
              <UiButton variant="outline" :disabled="submitting" @click="emit('close')">Batal</UiButton>
              <UiButton type="submit" :disabled="submitting">
                <PhCircleNotch v-if="submitting" :size="17" class="animate-spin" />
                <PhUserPlus v-else :size="17" />
                {{ submitting ? 'Menyimpan...' : user ? 'Simpan perubahan' : 'Tambah kasir' }}
              </UiButton>
            </div>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
