<script setup lang="ts">
import type { Component } from 'vue'
import {
  PhBank,
  PhCircleNotch,
  PhMoney,
  PhQrCode,
  PhShieldCheck,
  PhX,
} from '@phosphor-icons/vue'
import type { PaymentMethod, TransactionDetail } from '~/types/api'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  close: []
  completed: [transaction: TransactionDetail]
}>()

interface PaymentOption {
  value: PaymentMethod
  label: string
  detail: string
  icon: Component
}

const paymentOptions: PaymentOption[] = [
  { value: 'cash', label: 'Tunai', detail: 'Hitung kembalian otomatis', icon: PhMoney },
  { value: 'qris', label: 'QRIS', detail: 'Buka pembayaran Midtrans', icon: PhQrCode },
  { value: 'transfer', label: 'Transfer', detail: 'Pilih bank melalui Midtrans', icon: PhBank },
]

const cart = useCartStore()
const api = useApi()
const dialog = ref<HTMLElement | null>(null)
const paymentMethod = ref<PaymentMethod>('cash')
const cashReceived = ref('')
const isSubmitting = ref(false)
const errorMessage = ref('')
const idempotencyKey = ref('')
const requestSignature = ref('')

const parsedCash = computed(() => {
  const value = Number.parseInt(cashReceived.value, 10)
  return Number.isSafeInteger(value) && value >= 0 ? value : 0
})
const cashShortfall = computed(() => Math.max(cart.total - parsedCash.value, 0))
const changeAmount = computed(() => Math.max(parsedCash.value - cart.total, 0))
const canSubmit = computed(() => {
  if (!cart.customerName.trim() || cart.items.length === 0 || isSubmitting.value) return false
  return paymentMethod.value !== 'cash' || parsedCash.value >= cart.total
})
const quickCashAmounts = computed(() => [...new Set([cart.total, 50_000, 100_000])]
  .filter(amount => amount > 0)
  .sort((a, b) => a - b))

watch(() => props.open, async (open) => {
  if (import.meta.client) {
    document.body.style.overflow = open ? 'hidden' : ''
  }
  if (!open) return
  paymentMethod.value = 'cash'
  cashReceived.value = ''
  errorMessage.value = ''
  await nextTick()
  dialog.value?.focus()
})

onMounted(() => {
  window.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  document.body.style.overflow = ''
})

function handleKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && props.open && !isSubmitting.value) {
    emit('close')
  }
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value)
}

function selectPayment(method: PaymentMethod): void {
  paymentMethod.value = method
  errorMessage.value = ''
  if (method !== 'cash') {
    cashReceived.value = ''
  }
}

function safeSnapURL(raw?: string): string | null {
  if (!raw) return null
  try {
    const url = new URL(raw)
    return url.protocol === 'https:' && url.hostname.endsWith('midtrans.com') ? url.href : null
  }
  catch {
    return null
  }
}

async function submitCheckout(): Promise<void> {
  errorMessage.value = ''
  if (!canSubmit.value) {
    errorMessage.value = cart.customerName.trim()
      ? 'Nominal tunai belum mencukupi total transaksi.'
      : 'Nama pelanggan wajib diisi sebelum pembayaran.'
    return
  }

  const payload: Record<string, unknown> = {
    customer_name: cart.customerName.trim(),
    order_type: cart.orderType,
    payment_method: paymentMethod.value,
    cash_received: paymentMethod.value === 'cash' ? parsedCash.value : 0,
    items: cart.items.map(item => ({
      product_id: item.productId,
      variant: item.variant,
      quantity: item.quantity,
    })),
  }
  const signature = JSON.stringify(payload)
  if (requestSignature.value !== signature || !idempotencyKey.value) {
    requestSignature.value = signature
    idempotencyKey.value = crypto.randomUUID()
  }

  let paymentWindow: Window | null = null
  if (paymentMethod.value !== 'cash' && import.meta.client) {
    paymentWindow = window.open('about:blank', '_blank')
    if (paymentWindow) {
      paymentWindow.opener = null
      paymentWindow.document.title = 'Menyiapkan pembayaran KopiCok'
    }
  }

  isSubmitting.value = true
  try {
    const transaction = await api.request<TransactionDetail>('/pos/checkout', {
      method: 'POST',
      headers: { 'Idempotency-Key': idempotencyKey.value },
      body: payload,
    })

    if (paymentMethod.value !== 'cash') {
      const target = safeSnapURL(transaction.snap_token_url)
      if (!target) {
        paymentWindow?.close()
        cart.clear()
        idempotencyKey.value = ''
        requestSignature.value = ''
        emit('completed', transaction)
        return
      }
      if (paymentWindow) {
        paymentWindow.location.href = target
      }
      else {
        window.open(target, '_blank', 'noopener,noreferrer')
      }
    }

    cart.clear()
    idempotencyKey.value = ''
    requestSignature.value = ''
    emit('completed', transaction)
  }
  catch (error) {
    paymentWindow?.close()
    errorMessage.value = error instanceof Error
      ? error.message
      : 'Pembayaran tidak dapat diproses. Coba lagi.'
  }
  finally {
    isSubmitting.value = false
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
        class="fixed inset-0 z-50 grid items-end bg-black/35 p-0 sm:place-items-center sm:p-5"
        @mousedown.self="!isSubmitting && emit('close')"
      >
        <section
          ref="dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="checkout-title"
          tabindex="-1"
          class="max-h-[96dvh] w-full overflow-y-auto rounded-t-xl border border-border bg-card sm:max-w-xl sm:rounded-xl"
        >
          <header class="flex items-start justify-between border-b border-border px-5 py-5 sm:px-6">
            <div>
              <h2 id="checkout-title" class="text-xl font-semibold tracking-[-0.03em]">Selesaikan pembayaran</h2>
              <p class="mt-1 text-sm text-muted-foreground">{{ cart.itemCount }} item untuk {{ cart.customerName || 'pelanggan' }}</p>
            </div>
            <UiButton
              variant="ghost"
              size="icon-sm"
              aria-label="Tutup pembayaran"
              :disabled="isSubmitting"
              @click="emit('close')"
            >
              <PhX :size="19" />
            </UiButton>
          </header>

          <form class="space-y-6 px-5 py-5 sm:px-6" @submit.prevent="submitCheckout">
            <div>
              <p class="mb-3 text-sm font-medium">Metode pembayaran</p>
              <div class="grid grid-cols-3 gap-2" role="radiogroup" aria-label="Metode pembayaran">
                <button
                  v-for="option in paymentOptions"
                  :key="option.value"
                  type="button"
                  role="radio"
                  :aria-checked="paymentMethod === option.value"
                  class="flex min-h-24 flex-col items-start rounded-lg border p-3 text-left transition-colors focus-visible:ring-[3px] focus-visible:ring-ring/20"
                  :class="paymentMethod === option.value ? 'border-foreground bg-secondary' : 'border-border bg-card hover:bg-secondary/55'"
                  @click="selectPayment(option.value)"
                >
                  <component :is="option.icon" :size="21" />
                  <span class="mt-3 text-sm font-semibold">{{ option.label }}</span>
                  <span class="mt-0.5 hidden text-xs leading-4 text-muted-foreground sm:block">{{ option.detail }}</span>
                </button>
              </div>
            </div>

            <div v-if="paymentMethod === 'cash'" class="space-y-4">
              <div class="space-y-2">
                <label for="cash-received" class="text-sm font-medium">Uang diterima</label>
                <UiInput
                  id="cash-received"
                  v-model="cashReceived"
                  type="number"
                  inputmode="numeric"
                  min="0"
                  step="1000"
                  placeholder="Masukkan nominal Rupiah"
                />
              </div>
              <div>
                <p class="mb-2 text-xs font-medium text-muted-foreground">Pilih cepat</p>
                <div class="flex flex-wrap gap-2">
                  <UiButton
                    v-for="amount in quickCashAmounts"
                    :key="amount"
                    type="button"
                    variant="outline"
                    size="sm"
                    :disabled="amount < cart.total"
                    @click="cashReceived = String(amount)"
                  >
                    {{ amount === cart.total ? 'Uang pas' : formatCurrency(amount) }}
                  </UiButton>
                </div>
              </div>
              <div
                class="flex items-center justify-between rounded-lg px-4 py-3 text-sm"
                :class="cashShortfall > 0 ? 'bg-[#f8e9e7] text-destructive' : 'bg-accent text-accent-foreground'"
              >
                <span>{{ cashShortfall > 0 ? 'Masih kurang' : 'Kembalian' }}</span>
                <strong>{{ formatCurrency(cashShortfall > 0 ? cashShortfall : changeAmount) }}</strong>
              </div>
            </div>

            <div v-else class="flex gap-3 rounded-lg bg-[#eef3f6] px-4 py-4 text-sm text-[#315f77]">
              <PhShieldCheck :size="21" class="mt-0.5 shrink-0" weight="fill" />
              <p class="leading-5">
                Setelah transaksi dibuat, halaman pembayaran aman Midtrans akan dibuka di tab baru.
              </p>
            </div>

            <div v-if="errorMessage" role="alert" class="rounded-lg border border-destructive/25 bg-destructive/6 px-4 py-3 text-sm text-destructive">
              {{ errorMessage }}
            </div>

            <div class="border-t border-border pt-5">
              <div class="mb-4 flex items-end justify-between">
                <span class="text-sm text-muted-foreground">Total pembayaran</span>
                <strong class="text-2xl tracking-[-0.035em]">{{ formatCurrency(cart.total) }}</strong>
              </div>
              <UiButton type="submit" size="lg" class="w-full" :disabled="!canSubmit">
                <PhCircleNotch v-if="isSubmitting" :size="19" class="animate-spin" />
                {{ isSubmitting ? 'Memproses...' : paymentMethod === 'cash' ? 'Selesaikan pembayaran' : 'Lanjut ke Midtrans' }}
              </UiButton>
            </div>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
