<script setup lang="ts">
import { PhFire, PhSnowflake, PhX } from '@phosphor-icons/vue'
import type { OrderVariant, Product } from '~/types/api'

const props = defineProps<{
  open: boolean
  product: Product | null
}>()

const emit = defineEmits<{
  close: []
  select: [variant: OrderVariant]
}>()

const dialog = ref<HTMLElement | null>(null)
const firstChoice = ref<HTMLButtonElement | null>(null)
let previousActiveElement: HTMLElement | null = null
let previousBodyOverflow = ''

watch(() => props.open, async (open) => {
  if (!import.meta.client) return
  if (open) {
    previousActiveElement = document.activeElement instanceof HTMLElement
      ? document.activeElement
      : null
    previousBodyOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    await nextTick()
    firstChoice.value?.focus()
    return
  }
  restorePageState()
})

onMounted(() => window.addEventListener('keydown', handleKeydown))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  restorePageState()
})

function handleKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && props.open) emit('close')
}

function restorePageState(): void {
  if (!import.meta.client) return
  document.body.style.overflow = previousBodyOverflow
  previousActiveElement?.focus()
  previousActiveElement = null
}

function select(variant: OrderVariant): void {
  emit('select', variant)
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
        v-if="open && product"
        class="fixed inset-0 z-50 grid items-end bg-black/35 sm:place-items-center sm:p-5"
        @mousedown.self="emit('close')"
      >
        <section
          ref="dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="variant-dialog-title"
          aria-describedby="variant-dialog-description"
          tabindex="-1"
          class="w-full rounded-t-xl border border-border bg-card px-5 pb-6 pt-5 focus:outline-none sm:max-w-md sm:rounded-xl sm:p-6"
        >
          <header class="flex items-start justify-between gap-5">
            <div class="min-w-0">
              <h2 id="variant-dialog-title" class="text-xl font-semibold tracking-[-0.03em]">Pilih varian</h2>
              <p id="variant-dialog-description" class="mt-1 truncate text-sm text-muted-foreground">
                {{ product.name }}
              </p>
            </div>
            <UiButton variant="ghost" size="icon-sm" aria-label="Tutup pilihan varian" @click="emit('close')">
              <PhX :size="18" />
            </UiButton>
          </header>

          <div class="mt-6 grid grid-cols-2 gap-3">
            <button
              ref="firstChoice"
              type="button"
              class="flex min-h-28 flex-col items-center justify-center rounded-xl border border-[#cad9e2] bg-[#eef3f6] px-4 text-[#315f77] transition-colors hover:bg-[#e4edf2] focus-visible:ring-[3px] focus-visible:ring-[#315f77]/20"
              @click="select('ice')"
            >
              <PhSnowflake :size="27" weight="fill" />
              <span class="mt-3 text-base font-semibold">Ice</span>
              <span class="mt-0.5 text-xs">Dingin</span>
            </button>
            <button
              type="button"
              class="flex min-h-28 flex-col items-center justify-center rounded-xl border border-[#ead7c7] bg-[#f7efe1] px-4 text-[#805b25] transition-colors hover:bg-[#f2e6d4] focus-visible:ring-[3px] focus-visible:ring-[#805b25]/20"
              @click="select('hot')"
            >
              <PhFire :size="27" weight="fill" />
              <span class="mt-3 text-base font-semibold">Hot</span>
              <span class="mt-0.5 text-xs">Panas</span>
            </button>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
