<script setup lang="ts">
import { PhPrinter, PhX } from '@phosphor-icons/vue'
import type { TransactionDetail } from '~/types/api'

const props = defineProps<{
  open: boolean
  transaction: TransactionDetail | null
}>()

const emit = defineEmits<{
  close: []
}>()

const dialogRef = ref<HTMLElement | null>(null)
let previousActiveElement: HTMLElement | null = null
let previousBodyOverflow = ''

const receiptOrderId = computed(() => {
  return props.transaction?.midtrans_order_id
    || props.transaction?.transaction_number
    || '-'
})

const paymentStatusLabel = computed(() => {
  const transaction = props.transaction
  if (!transaction) return '-'
  if (transaction.payment_status === 'paid') {
    return transaction.payment_method === 'cash'
      ? 'LUNAS - TUNAI'
      : 'LUNAS - MIDTRANS'
  }

  const labels: Record<string, string> = {
    pending: 'MENUNGGU PEMBAYARAN',
    failed: 'PEMBAYARAN GAGAL',
    expired: 'PEMBAYARAN KEDALUWARSA',
    cancelled: 'PEMBAYARAN DIBATALKAN',
    refunded: 'DANA DIKEMBALIKAN',
  }
  return labels[transaction.payment_status] ?? transaction.payment_status.toLocaleUpperCase('id-ID')
})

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

function formatMoney(value: number): string {
  return `Rp${new Intl.NumberFormat('id-ID', {
    maximumFractionDigits: 0,
  }).format(value)}`
}

function formatDateTime(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value || '-'

  return new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
    timeZone: 'Asia/Jakarta',
  }).format(date)
}

function orderTypeLabel(value: TransactionDetail['order_type']): string {
  return value === 'dine_in' ? 'Dine-in' : 'Takeaway'
}

function variantLabel(value: TransactionDetail['items'][number]['variant']): string {
  if (value === 'ice') return 'Ice'
  if (value === 'hot') return 'Hot'
  return ''
}

function close(): void {
  emit('close')
}

async function printReceipt(): Promise<void> {
  await nextTick()
  window.print()
}
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open && transaction"
      class="receipt-dialog fixed inset-0 z-50 grid place-items-center overflow-y-auto bg-[#1c1917]/45 p-4 sm:p-6"
      @click.self="close"
    >
      <section
        ref="dialogRef"
        role="dialog"
        aria-modal="true"
        aria-labelledby="receipt-dialog-title"
        aria-describedby="receipt-dialog-description"
        tabindex="-1"
        class="receipt-screen-panel my-auto w-full max-w-sm rounded-xl bg-[#f7f6f3] focus:outline-none"
        @keydown.esc="close"
      >
        <header class="receipt-screen-only flex items-start justify-between gap-4 border-b border-[#e7e5e4] px-5 py-4">
          <div>
            <h2 id="receipt-dialog-title" class="text-base font-semibold tracking-[-0.02em] text-[#1c1917]">
              Struk siap dicetak
            </h2>
            <p id="receipt-dialog-description" class="mt-1 text-sm leading-5 text-[#78716c]">
              Gunakan ukuran kertas 58 mm pada dialog printer.
            </p>
          </div>
          <button
            type="button"
            aria-label="Tutup struk"
            class="grid size-9 shrink-0 place-items-center rounded-md text-[#57534e] transition-colors hover:bg-[#ebe8e3] focus-visible:ring-[3px] focus-visible:ring-[#78716c]/25"
            @click="close"
          >
            <PhX :size="18" weight="bold" />
          </button>
        </header>

        <div class="flex justify-center px-5 py-6">
          <article id="thermal-receipt" class="receipt-print-area bg-white px-3 py-4 text-[#111111]">
            <header class="receipt-center">
              <p class="receipt-store-name">KopiCok</p>
              <p>BUKTI PEMBAYARAN</p>
            </header>

            <div class="receipt-divider" aria-hidden="true" />

            <dl class="receipt-meta">
              <div>
                <dt>Order ID</dt>
                <dd>{{ receiptOrderId }}</dd>
              </div>
              <div>
                <dt>Waktu</dt>
                <dd>{{ formatDateTime(transaction.created_at) }} WIB</dd>
              </div>
              <div>
                <dt>Kasir</dt>
                <dd>{{ transaction.cashier_name_snapshot }}</dd>
              </div>
              <div>
                <dt>Pelanggan</dt>
                <dd>{{ transaction.customer_name }}</dd>
              </div>
              <div>
                <dt>Pesanan</dt>
                <dd>{{ orderTypeLabel(transaction.order_type) }}</dd>
              </div>
            </dl>

            <div class="receipt-divider" aria-hidden="true" />

            <div class="receipt-items" aria-label="Daftar item transaksi">
              <div v-for="item in transaction.items" :key="item.id" class="receipt-item">
                <p class="receipt-item-name">{{ item.product_name_snapshot }}</p>
                <p v-if="variantLabel(item.variant)" class="receipt-item-variant">Varian: {{ variantLabel(item.variant) }}</p>
                <div class="receipt-row">
                  <span>{{ item.quantity }} x {{ formatMoney(item.unit_price) }}</span>
                  <span>{{ formatMoney(item.subtotal) }}</span>
                </div>
              </div>
            </div>

            <div class="receipt-divider" aria-hidden="true" />

            <div class="receipt-total receipt-row">
              <span>GRAND TOTAL</span>
              <span>{{ formatMoney(transaction.total_amount) }}</span>
            </div>
            <div v-if="transaction.payment_method === 'cash'" class="receipt-payment-breakdown">
              <div class="receipt-row">
                <span>Tunai</span>
                <span>{{ formatMoney(transaction.cash_received) }}</span>
              </div>
              <div class="receipt-row">
                <span>Kembali</span>
                <span>{{ formatMoney(transaction.change_amount) }}</span>
              </div>
            </div>

            <div class="receipt-divider" aria-hidden="true" />

            <div class="receipt-center receipt-status">
              <p>STATUS PEMBAYARAN</p>
              <strong>{{ paymentStatusLabel }}</strong>
            </div>

            <footer class="receipt-center receipt-footer">
              <p>Terima kasih!</p>
            </footer>
          </article>
        </div>

        <footer class="receipt-screen-only flex gap-3 border-t border-[#e7e5e4] px-5 py-4">
          <UiButton variant="outline" class="flex-1" @click="close">
            Nanti saja
          </UiButton>
          <UiButton class="flex-1" @click="printReceipt">
            <PhPrinter :size="18" weight="bold" />
            Cetak 58 mm
          </UiButton>
        </footer>
      </section>
    </div>
  </Teleport>
</template>

<style>
.receipt-print-area {
  box-sizing: border-box;
  width: 100%;
  max-width: 250px;
  font-family: "Courier New", Courier, ui-monospace, monospace;
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  line-height: 1.35;
}

.receipt-center {
  text-align: center;
}

.receipt-store-name {
  font-size: 18px;
  font-weight: 700;
  letter-spacing: -0.02em;
}

.receipt-divider {
  margin-block: 10px;
  border-top: 1px dashed currentColor;
}

.receipt-meta {
  display: grid;
  gap: 3px;
  margin: 0;
}

.receipt-meta > div,
.receipt-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
}

.receipt-meta dt {
  flex: 0 0 auto;
}

.receipt-meta dd {
  min-width: 0;
  margin: 0;
  overflow-wrap: anywhere;
  text-align: right;
}

.receipt-items {
  display: grid;
  gap: 8px;
}

.receipt-item-name {
  overflow-wrap: anywhere;
  font-weight: 700;
}

.receipt-item-variant {
  margin-block: 1px 2px;
  overflow-wrap: anywhere;
}

.receipt-item .receipt-row span:first-child {
  min-width: 0;
  overflow-wrap: anywhere;
}

.receipt-item .receipt-row span:last-child,
.receipt-total span:last-child,
.receipt-payment-breakdown .receipt-row span:last-child {
  flex: 0 0 auto;
  white-space: nowrap;
}

.receipt-total {
  font-size: 12px;
  font-weight: 700;
}

.receipt-payment-breakdown {
  display: grid;
  gap: 2px;
  margin-block-start: 5px;
}

.receipt-status strong {
  display: block;
  margin-block-start: 3px;
  font-size: 12px;
}

.receipt-footer {
  margin-block-start: 18px;
}

@page {
  size: 58mm auto;
  margin: 0;
}

@media print {
  html,
  body {
    width: 58mm !important;
    margin: 0 !important;
    padding: 0 !important;
    background: #ffffff !important;
  }

  body * {
    visibility: hidden !important;
  }

  .receipt-dialog,
  .receipt-screen-panel {
    position: static !important;
    display: block !important;
    width: 58mm !important;
    max-width: none !important;
    min-height: 0 !important;
    margin: 0 !important;
    padding: 0 !important;
    overflow: visible !important;
    border: 0 !important;
    border-radius: 0 !important;
    background: #ffffff !important;
    box-shadow: none !important;
  }

  .receipt-print-area,
  .receipt-print-area * {
    visibility: visible !important;
  }

  .receipt-print-area {
    position: absolute !important;
    inset-block-start: 0 !important;
    inset-inline-start: 5mm !important;
    box-sizing: border-box !important;
    width: 48mm !important;
    max-width: none !important;
    margin: 0 !important;
    padding: 2mm 0 !important;
    border: 0 !important;
    background: #ffffff !important;
    color: #000000 !important;
    box-shadow: none !important;
    font-size: 2.6mm !important;
    print-color-adjust: exact;
  }

  .receipt-screen-only {
    display: none !important;
  }
}
</style>
