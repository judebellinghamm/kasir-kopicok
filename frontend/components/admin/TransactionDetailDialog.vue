<script setup lang="ts">
import {
  PhCircleNotch,
  PhPrinter,
  PhReceipt,
  PhWarningCircle,
  PhX,
} from '@phosphor-icons/vue'
import type { PaymentStatus, TransactionDetail } from '~/types/api'

const props = defineProps<{
  open: boolean
  transaction: TransactionDetail | null
  loading: boolean
  error: string
}>()

const emit = defineEmits<{
  close: []
  retry: []
  print: []
}>()

const dialogRef = ref<HTMLElement | null>(null)
let previousActiveElement: HTMLElement | null = null
let previousBodyOverflow = ''

watch(
  () => props.open,
  async (isOpen) => {
    if (!import.meta.client) return
    if (isOpen) {
      previousActiveElement = document.activeElement instanceof HTMLElement
        ? document.activeElement
        : null
      previousBodyOverflow = document.body.style.overflow
      document.body.style.overflow = 'hidden'
      await nextTick()
      dialogRef.value?.focus()
      return
    }
    restorePageState()
  },
)

onBeforeUnmount(restorePageState)

function restorePageState(): void {
  if (!import.meta.client) return
  document.body.style.overflow = previousBodyOverflow
  previousActiveElement?.focus()
  previousActiveElement = null
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value)
}

function formatDateTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value || '-'
  return new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'long',
    timeStyle: 'short',
    timeZone: 'Asia/Jakarta',
  }).format(date)
}

function statusLabel(status: PaymentStatus): string {
  const labels: Record<PaymentStatus, string> = {
    paid: 'Lunas',
    pending: 'Menunggu',
    failed: 'Gagal',
    expired: 'Kedaluwarsa',
    cancelled: 'Dibatalkan',
    refunded: 'Dikembalikan',
  }
  return labels[status]
}

function statusClass(status: PaymentStatus): string {
  if (status === 'paid') return 'bg-accent text-accent-foreground'
  if (status === 'pending') return 'bg-[#fbf3db] text-[#956400]'
  if (status === 'refunded') return 'bg-[#e1f3fe] text-[#1f6c9f]'
  return 'bg-destructive/10 text-destructive'
}

function paymentMethodLabel(value: TransactionDetail['payment_method']): string {
  const labels: Record<TransactionDetail['payment_method'], string> = {
    cash: 'Tunai',
    qris: 'QRIS',
    transfer: 'Transfer',
  }
  return labels[value]
}

function orderTypeLabel(value: TransactionDetail['order_type']): string {
  return value === 'dine_in' ? 'Dine-in' : 'Takeaway'
}

function variantLabel(value: TransactionDetail['items'][number]['variant']): string {
  if (value === 'ice') return 'Ice'
  if (value === 'hot') return 'Hot'
  return 'Tanpa varian'
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-40 grid place-items-center overflow-y-auto bg-[#1c1917]/45 p-4 sm:p-6"
      @click.self="emit('close')"
    >
      <section
        ref="dialogRef"
        role="dialog"
        aria-modal="true"
        aria-labelledby="transaction-detail-title"
        aria-describedby="transaction-detail-description"
        tabindex="-1"
        class="my-auto flex max-h-[min(90dvh,52rem)] w-full max-w-2xl flex-col overflow-hidden rounded-xl border border-border bg-card focus:outline-none"
        @keydown.esc="emit('close')"
      >
        <header class="flex items-start justify-between gap-4 border-b border-border px-5 py-4 sm:px-6">
          <div class="min-w-0">
            <h2 id="transaction-detail-title" class="text-lg font-semibold tracking-[-0.025em]">
              Detail transaksi
            </h2>
            <p id="transaction-detail-description" class="mt-1 truncate text-sm text-muted-foreground">
              {{ transaction?.transaction_number || 'Memuat snapshot pesanan...' }}
            </p>
          </div>
          <button
            type="button"
            aria-label="Tutup detail transaksi"
            class="grid size-9 shrink-0 place-items-center rounded-md text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/25"
            @click="emit('close')"
          >
            <PhX :size="18" weight="bold" />
          </button>
        </header>

        <div class="min-h-0 flex-1 overflow-y-auto">
          <div v-if="loading" class="grid min-h-96 place-items-center px-6 py-12" aria-busy="true">
            <div class="text-center">
              <PhCircleNotch :size="26" class="mx-auto animate-spin text-muted-foreground" />
              <p class="mt-3 text-sm text-muted-foreground">Memuat rincian pesanan...</p>
            </div>
          </div>

          <div v-else-if="error" class="grid min-h-96 place-items-center px-6 py-12 text-center">
            <div class="max-w-sm">
              <PhWarningCircle :size="30" class="mx-auto text-destructive" />
              <h3 class="mt-3 font-semibold">Detail belum dapat dimuat</h3>
              <p class="mt-1 text-sm leading-6 text-muted-foreground">{{ error }}</p>
              <UiButton class="mt-5" variant="outline" @click="emit('retry')">Coba lagi</UiButton>
            </div>
          </div>

          <template v-else-if="transaction">
            <div class="grid gap-x-8 gap-y-4 border-b border-border px-5 py-5 sm:grid-cols-2 sm:px-6">
              <div>
                <p class="text-xs text-muted-foreground">Waktu transaksi</p>
                <p class="mt-1 text-sm font-medium">{{ formatDateTime(transaction.created_at) }} WIB</p>
              </div>
              <div>
                <p class="text-xs text-muted-foreground">Status pembayaran</p>
                <span
                  class="mt-1 inline-flex rounded-full px-2.5 py-1 text-xs font-semibold"
                  :class="statusClass(transaction.payment_status)"
                >
                  {{ statusLabel(transaction.payment_status) }}
                </span>
              </div>
              <div>
                <p class="text-xs text-muted-foreground">Pelanggan</p>
                <p class="mt-1 text-sm font-medium">{{ transaction.customer_name }}</p>
              </div>
              <div>
                <p class="text-xs text-muted-foreground">Kasir</p>
                <p class="mt-1 text-sm font-medium">{{ transaction.cashier_name_snapshot }}</p>
              </div>
              <div>
                <p class="text-xs text-muted-foreground">Tipe pesanan</p>
                <p class="mt-1 text-sm font-medium">{{ orderTypeLabel(transaction.order_type) }}</p>
              </div>
              <div>
                <p class="text-xs text-muted-foreground">Metode pembayaran</p>
                <p class="mt-1 text-sm font-medium">{{ paymentMethodLabel(transaction.payment_method) }}</p>
              </div>
            </div>

            <section aria-labelledby="transaction-items-title">
              <div class="flex items-center justify-between gap-4 border-b border-border px-5 py-4 sm:px-6">
                <h3 id="transaction-items-title" class="font-semibold">Item pesanan</h3>
                <p class="text-xs text-muted-foreground">{{ transaction.items.length }} baris</p>
              </div>

              <div v-if="transaction.items.length === 0" class="px-5 py-10 text-center sm:px-6">
                <PhReceipt :size="27" class="mx-auto text-muted-foreground" />
                <p class="mt-3 text-sm font-medium">Tidak ada item tersimpan</p>
                <p class="mt-1 text-xs text-muted-foreground">Data transaksi tersedia, tetapi snapshot item kosong.</p>
              </div>

              <div v-else class="divide-y divide-border">
                <article
                  v-for="item in transaction.items"
                  :key="item.id"
                  class="grid grid-cols-[minmax(0,1fr)_auto] gap-4 px-5 py-4 sm:px-6"
                >
                  <div class="min-w-0">
                    <p class="font-medium">{{ item.product_name_snapshot }}</p>
                    <p class="mt-1 text-xs text-muted-foreground">
                      {{ variantLabel(item.variant) }} · {{ item.quantity }} × {{ formatCurrency(item.unit_price) }}
                    </p>
                  </div>
                  <p class="text-sm font-semibold tabular-nums">{{ formatCurrency(item.subtotal) }}</p>
                </article>
              </div>
            </section>

            <dl class="border-t border-border bg-secondary/35 px-5 py-5 sm:px-6">
              <div class="flex items-center justify-between gap-5 text-base font-semibold">
                <dt>Total</dt>
                <dd class="tabular-nums">{{ formatCurrency(transaction.total_amount) }}</dd>
              </div>
              <template v-if="transaction.payment_method === 'cash'">
                <div class="mt-2 flex items-center justify-between gap-5 text-sm text-muted-foreground">
                  <dt>Uang diterima</dt>
                  <dd class="tabular-nums">{{ formatCurrency(transaction.cash_received) }}</dd>
                </div>
                <div class="mt-1 flex items-center justify-between gap-5 text-sm text-muted-foreground">
                  <dt>Kembalian</dt>
                  <dd class="tabular-nums">{{ formatCurrency(transaction.change_amount) }}</dd>
                </div>
              </template>
            </dl>
          </template>
        </div>

        <footer class="flex flex-col-reverse gap-3 border-t border-border px-5 py-4 sm:flex-row sm:justify-end sm:px-6">
          <UiButton variant="outline" @click="emit('close')">Tutup</UiButton>
          <UiButton :disabled="!transaction || loading || Boolean(error)" @click="emit('print')">
            <PhPrinter :size="18" weight="bold" />
            Print ulang
          </UiButton>
        </footer>
      </section>
    </div>
  </Teleport>
</template>
