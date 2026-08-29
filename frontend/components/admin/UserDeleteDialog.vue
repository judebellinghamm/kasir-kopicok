<script setup lang="ts">
import { PhCircleNotch, PhTrash, PhX } from '@phosphor-icons/vue'
import type { ManagedCashier } from '~/types/api'

const props = defineProps<{
  open: boolean
  user: ManagedCashier | null
  submitting: boolean
  serverError: string
}>()

const emit = defineEmits<{
  close: []
  confirm: []
}>()

const dialog = ref<HTMLElement | null>(null)
let previouslyFocused: HTMLElement | null = null

watch(() => props.open, async (open) => {
  if (!import.meta.client) return
  document.body.style.overflow = open ? 'hidden' : ''
  if (!open) {
    previouslyFocused?.focus()
    previouslyFocused = null
    return
  }
  previouslyFocused = document.activeElement instanceof HTMLElement ? document.activeElement : null
  await nextTick()
  dialog.value?.focus()
})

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
          role="alertdialog"
          aria-modal="true"
          aria-labelledby="delete-user-title"
          aria-describedby="delete-user-description"
          tabindex="-1"
          class="w-full rounded-t-xl border border-border bg-card sm:max-w-md sm:rounded-xl"
        >
          <header class="flex items-start justify-between px-5 pt-5 sm:px-6 sm:pt-6">
            <span class="grid size-10 place-items-center rounded-lg bg-destructive/10 text-destructive">
              <PhTrash :size="20" />
            </span>
            <UiButton
              variant="ghost"
              size="icon-sm"
              aria-label="Tutup konfirmasi hapus akun"
              :disabled="submitting"
              @click="emit('close')"
            >
              <PhX :size="19" />
            </UiButton>
          </header>

          <div class="px-5 pb-5 pt-4 sm:px-6 sm:pb-6">
            <h2 id="delete-user-title" class="text-xl font-semibold tracking-[-0.03em]">Hapus akses kasir?</h2>
            <p id="delete-user-description" class="mt-2 text-sm leading-6 text-muted-foreground">
              Akun <strong class="font-semibold text-foreground">{{ user?.name }}</strong> akan dinonaktifkan dan tidak bisa login. Data akun serta nama kasir pada riwayat transaksi tetap tersimpan.
            </p>

            <p
              v-if="serverError"
              role="alert"
              class="mt-4 rounded-lg border border-destructive/20 bg-destructive/8 px-3.5 py-3 text-sm text-destructive"
            >
              {{ serverError }}
            </p>

            <div class="mt-6 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
              <UiButton variant="outline" :disabled="submitting" @click="emit('close')">Batal</UiButton>
              <UiButton variant="destructive" :disabled="submitting" @click="emit('confirm')">
                <PhCircleNotch v-if="submitting" :size="17" class="animate-spin" />
                <PhTrash v-else :size="17" />
                {{ submitting ? 'Menonaktifkan...' : 'Hapus akses' }}
              </UiButton>
            </div>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
