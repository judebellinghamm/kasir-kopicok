<script setup lang="ts">
import {
  PhArrowClockwise,
  PhCheckCircle,
  PhCircleNotch,
  PhCoffee,
  PhMagnifyingGlass,
  PhMinus,
  PhPlus,
  PhPrinter,
  PhReceipt,
  PhShoppingCartSimple,
  PhSignOut,
  PhSnowflake,
  PhSquaresFour,
  PhFire,
  PhTrash,
  PhWarningCircle,
  PhWifiHigh,
  PhWifiSlash,
  PhX,
} from '@phosphor-icons/vue'
import ProductImage from '~/components/ProductImage.vue'
import VariantSelectionDialog from '~/components/pos/VariantSelectionDialog.vue'
import type { Category, OrderVariant, PaymentStatusEvent, Product, TransactionDetail } from '~/types/api'

definePageMeta({ middleware: 'auth' })

const auth = useAuthStore()
const cart = useCartStore()
const api = useApi()
const paymentSocket = usePaymentStatusSocket()
const canAccessDashboard = computed(() => auth.hasAnyRole('admin', 'owner'))
const currentRoleLabel = computed(() => {
  if (auth.user?.role === 'admin') return 'Admin'
  if (auth.user?.role === 'owner') return 'Owner'
  return 'Kasir'
})
const categories = ref<Category[]>([])
const products = ref<Product[]>([])
const selectedCategory = ref<number | 'all'>('all')
const searchQuery = ref('')
const isLoading = ref(true)
const loadError = ref('')
const cartNotice = ref('')
const variantProduct = ref<Product | null>(null)
const checkoutOpen = ref(false)
const receiptOpen = ref(false)
const lastTransaction = ref<TransactionDetail | null>(null)

const filteredProducts = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase('id-ID')
  return products.value.filter((product) => {
    const categoryMatches = selectedCategory.value === 'all'
      || product.category_id === selectedCategory.value
    const searchMatches = !query || product.name.toLocaleLowerCase('id-ID').includes(query)
    return categoryMatches && searchMatches
  })
})

const paymentConnectionLabel = computed(() => {
  switch (paymentSocket.state.value) {
    case 'connected':
      return 'Terhubung · Menunggu konfirmasi Midtrans'
    case 'connecting':
      return 'Menghubungkan status pembayaran...'
    case 'reconnecting':
      return `Menyambungkan ulang (${paymentSocket.reconnectAttempt.value}/4)...`
    case 'error':
      return paymentSocket.errorMessage.value || 'Status otomatis belum dapat tersambung.'
    default:
      return 'Status pembayaran otomatis siap.'
  }
})

onMounted(loadMenu)

useSeoMeta({
  title: 'Point of Sale | KopiCok',
  description: 'Layar kasir utama KopiCok.',
})

async function loadMenu(): Promise<void> {
  isLoading.value = true
  loadError.value = ''
  try {
    const [categoryData, productData] = await Promise.all([
      api.request<Category[]>('/categories', { method: 'GET' }),
      api.request<Product[]>('/products', { method: 'GET' }),
    ])
    categories.value = categoryData
    products.value = productData
    cart.syncProducts(productData)
  }
  catch (error) {
    loadError.value = error instanceof Error
      ? error.message
      : 'Menu tidak dapat dimuat. Coba lagi.'
  }
  finally {
    isLoading.value = false
  }
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value)
}

function categoryName(categoryId: number): string {
  return categories.value.find(category => category.id === categoryId)?.name ?? 'Menu'
}

function initials(value: string): string {
  return value
    .split(/\s+/)
    .slice(0, 2)
    .map(part => part.charAt(0))
    .join('')
    .toLocaleUpperCase('id-ID')
}

function productTone(categoryId: number): string {
  const tones = ['bg-[#edf3ec] text-[#346538]', 'bg-[#eef3f6] text-[#315f77]', 'bg-[#f7efe1] text-[#805b25]', 'bg-[#f4e9e7] text-[#8a4541]']
  return tones[Math.abs(categoryId) % tones.length] ?? tones[0]!
}

function isUnavailable(product: Product): boolean {
  return product.stock <= 0 || product.availability_status === 'sold_out'
}

function requestVariant(product: Product): void {
  cartNotice.value = ''
  variantProduct.value = product
}

function closeVariantDialog(): void {
  variantProduct.value = null
}

function addToCart(variant: OrderVariant): void {
  const product = variantProduct.value
  if (!product) return
  if (!cart.add(product, variant)) {
    cartNotice.value = isUnavailable(product)
      ? `${product.name} sedang habis.`
      : `Jumlah ${product.name} sudah mencapai stok tersedia.`
    window.setTimeout(() => {
      cartNotice.value = ''
    }, 3000)
  }
  variantProduct.value = null
}

function variantLabel(variant: OrderVariant): string {
  return variant === 'ice' ? 'Ice' : 'Hot'
}

async function handleCheckoutCompleted(transaction: TransactionDetail): Promise<void> {
  paymentSocket.disconnect()
  checkoutOpen.value = false
  receiptOpen.value = false
  lastTransaction.value = transaction
  if (transaction.payment_status === 'pending' && transaction.midtrans_order_id) {
    paymentSocket.connect(transaction.midtrans_order_id, handlePaymentStatusEvent)
  }
  else if (transaction.payment_status === 'paid') {
    receiptOpen.value = true
  }
  await loadMenu()
}

function handlePaymentStatusEvent(event: PaymentStatusEvent): void {
  const transaction = lastTransaction.value
  if (!transaction || transaction.midtrans_order_id !== event.order_id) return
  lastTransaction.value = {
    ...transaction,
    payment_status: event.payment_status,
  }
  if (event.transaction_status === 'settlement' || event.payment_status === 'paid') {
    receiptOpen.value = true
  }
}

function dismissLastTransaction(): void {
  paymentSocket.disconnect()
  receiptOpen.value = false
  lastTransaction.value = null
}

function paymentNoticeTone(transaction: TransactionDetail): string {
  if (transaction.payment_status === 'paid') {
    return 'border-[#cbdcc8] bg-accent text-accent-foreground'
  }
  if (transaction.payment_status === 'pending') {
    return 'border-[#cad9e2] bg-[#eef3f6] text-[#315f77]'
  }
  return 'border-destructive/25 bg-destructive/6 text-destructive'
}

function paymentNoticeTitle(transaction: TransactionDetail): string {
  switch (transaction.payment_status) {
    case 'paid':
      return 'Pembayaran Berhasil / Lunas'
    case 'pending':
      return 'Menunggu pembayaran pelanggan'
    case 'expired':
      return 'Waktu pembayaran berakhir'
    case 'cancelled':
      return 'Pembayaran dibatalkan'
    case 'refunded':
      return 'Pembayaran dikembalikan'
    default:
      return 'Pembayaran belum berhasil'
  }
}

function paymentNoticeDescription(transaction: TransactionDetail): string {
  if (transaction.payment_status === 'paid') {
    return transaction.payment_method === 'cash'
      ? 'Pembayaran tunai sudah tercatat lunas.'
      : 'Midtrans telah mengonfirmasi pembayaran pelanggan.'
  }
  if (transaction.payment_status === 'pending') {
    return 'Halaman ini akan berubah otomatis setelah Midtrans mengonfirmasi pembayaran.'
  }
  return 'Periksa pembayaran di Midtrans sebelum meminta pelanggan mencoba kembali.'
}

async function logout(): Promise<void> {
  paymentSocket.disconnect()
  receiptOpen.value = false
  cart.clear()
  await auth.logout()
}
</script>

<template>
  <main class="min-h-[100dvh] bg-background">
    <header class="sticky top-0 z-30 flex h-[4.5rem] items-center justify-between border-b border-border bg-card px-4 sm:px-6">
      <div class="flex items-center gap-3">
        <span class="grid size-10 place-items-center rounded-lg bg-primary text-primary-foreground">
          <PhCoffee :size="22" weight="fill" />
        </span>
        <div>
          <p class="font-semibold tracking-[-0.025em]">KopiCok POS</p>
          <p class="text-xs text-muted-foreground">{{ auth.user?.name }} · {{ currentRoleLabel }}</p>
        </div>
      </div>

      <div class="flex items-center gap-1">
        <NuxtLink
          v-if="canAccessDashboard"
          to="/dashboard"
          class="inline-flex h-10 items-center gap-2 rounded-lg px-3 text-sm font-medium transition-colors hover:bg-secondary focus-visible:ring-[3px] focus-visible:ring-ring/20"
        >
          <PhSquaresFour :size="18" />
          <span class="hidden sm:inline">Dashboard</span>
        </NuxtLink>
        <UiButton variant="ghost" size="icon" aria-label="Keluar dari akun" @click="logout">
          <PhSignOut :size="20" />
        </UiButton>
      </div>
    </header>

    <div class="mx-auto grid max-w-[1600px] md:grid-cols-[minmax(0,1fr)_22rem] lg:grid-cols-[minmax(0,1fr)_25rem]">
      <section class="min-w-0 border-border px-4 py-5 sm:px-6 md:border-r md:py-6 lg:px-8">
        <div class="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
          <div>
            <p class="text-sm font-medium text-accent-foreground">Menu hari ini</p>
            <h1 class="mt-1 text-3xl font-semibold tracking-[-0.04em]">Pilih pesanan</h1>
          </div>
          <div class="relative w-full lg:max-w-xs">
            <PhMagnifyingGlass :size="19" class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-muted-foreground" />
            <UiInput
              v-model="searchQuery"
              type="search"
              placeholder="Cari nama menu"
              aria-label="Cari nama menu"
              class="pl-10"
            />
          </div>
        </div>

        <div class="mt-5 flex gap-2 overflow-x-auto pb-1" aria-label="Filter kategori">
          <button
            type="button"
            class="h-10 shrink-0 rounded-lg border px-4 text-sm font-medium transition-colors focus-visible:ring-[3px] focus-visible:ring-ring/20"
            :class="selectedCategory === 'all' ? 'border-foreground bg-primary text-primary-foreground' : 'border-border bg-card hover:bg-secondary'"
            :aria-pressed="selectedCategory === 'all'"
            @click="selectedCategory = 'all'"
          >
            Semua
          </button>
          <button
            v-for="category in categories"
            :key="category.id"
            type="button"
            class="h-10 shrink-0 rounded-lg border px-4 text-sm font-medium transition-colors focus-visible:ring-[3px] focus-visible:ring-ring/20"
            :class="selectedCategory === category.id ? 'border-foreground bg-primary text-primary-foreground' : 'border-border bg-card hover:bg-secondary'"
            :aria-pressed="selectedCategory === category.id"
            @click="selectedCategory = category.id"
          >
            {{ category.name }}
          </button>
        </div>

        <div
          v-if="lastTransaction"
          class="mt-5 flex items-start justify-between gap-4 rounded-xl border px-4 py-4"
          :class="paymentNoticeTone(lastTransaction)"
          role="status"
          aria-live="polite"
        >
          <div class="flex gap-3">
            <PhCheckCircle v-if="lastTransaction.payment_status === 'paid'" :size="22" class="mt-0.5 shrink-0" weight="fill" />
            <PhCircleNotch v-else-if="lastTransaction.payment_status === 'pending'" :size="22" class="mt-0.5 shrink-0 animate-spin" />
            <PhWarningCircle v-else :size="22" class="mt-0.5 shrink-0" weight="fill" />
            <div class="min-w-0">
              <p class="text-sm font-semibold">{{ paymentNoticeTitle(lastTransaction) }}</p>
              <p class="mt-0.5 break-words text-xs leading-5">
                {{ paymentNoticeDescription(lastTransaction) }}
              </p>
              <p class="mt-1 break-all text-xs opacity-75">Transaksi {{ lastTransaction.transaction_number }}</p>
              <div
                v-if="lastTransaction.payment_status === 'pending'"
                class="mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs font-medium"
              >
                <PhWifiHigh v-if="paymentSocket.state.value === 'connected'" :size="16" weight="bold" />
                <PhWifiSlash v-else-if="paymentSocket.state.value === 'error'" :size="16" weight="bold" />
                <PhCircleNotch v-else :size="16" class="animate-spin" />
                <span>{{ paymentConnectionLabel }}</span>
                <button
                  v-if="paymentSocket.state.value === 'error'"
                  type="button"
                  class="font-semibold underline underline-offset-4 focus-visible:ring-[3px] focus-visible:ring-ring/20"
                  @click="paymentSocket.retry"
                >
                  Sambungkan lagi
                </button>
              </div>
              <a
                v-if="lastTransaction.snap_token_url"
                :href="lastTransaction.snap_token_url"
                target="_blank"
                rel="noopener noreferrer"
                class="mt-2 inline-block text-xs font-semibold underline underline-offset-4 focus-visible:ring-[3px] focus-visible:ring-ring/20"
              >Buka kembali pembayaran</a>
              <button
                v-if="lastTransaction.payment_status === 'paid'"
                type="button"
                class="mt-2 inline-flex items-center gap-1.5 text-xs font-semibold underline underline-offset-4 focus-visible:ring-[3px] focus-visible:ring-ring/20"
                @click="receiptOpen = true"
              >
                <PhPrinter :size="15" weight="bold" />
                Cetak struk
              </button>
            </div>
          </div>
          <button type="button" aria-label="Tutup notifikasi" class="shrink-0 rounded-md p-1 hover:bg-white/50 focus-visible:ring-[3px] focus-visible:ring-ring/20" @click="dismissLastTransaction">
            <PhX :size="17" />
          </button>
        </div>

        <div v-if="cartNotice" class="mt-5 rounded-lg border border-[#ead6a5] bg-[#f7efe1] px-4 py-3 text-sm text-[#805b25]" role="status">
          {{ cartNotice }}
        </div>

        <div v-if="isLoading" class="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-4" aria-label="Memuat menu">
          <div v-for="index in 8" :key="index" class="overflow-hidden rounded-xl border border-border bg-card">
            <div class="h-24 animate-pulse bg-muted" />
            <div class="space-y-3 p-4">
              <div class="h-3 w-16 animate-pulse rounded bg-muted" />
              <div class="h-5 w-3/4 animate-pulse rounded bg-muted" />
              <div class="h-4 w-1/2 animate-pulse rounded bg-muted" />
            </div>
          </div>
        </div>

        <div v-else-if="loadError" class="mt-6 flex min-h-72 flex-col items-center justify-center rounded-xl border border-dashed border-border bg-card px-6 text-center">
          <PhArrowClockwise :size="30" class="text-muted-foreground" />
          <h2 class="mt-4 font-semibold">Menu belum dapat dimuat</h2>
          <p class="mt-1 max-w-sm text-sm leading-6 text-muted-foreground">{{ loadError }}</p>
          <UiButton class="mt-5" variant="outline" @click="loadMenu">
            <PhArrowClockwise :size="17" />
            Coba lagi
          </UiButton>
        </div>

        <div v-else-if="filteredProducts.length === 0" class="mt-6 flex min-h-72 flex-col items-center justify-center rounded-xl border border-dashed border-border bg-card px-6 text-center">
          <PhCoffee :size="32" class="text-muted-foreground" />
          <h2 class="mt-4 font-semibold">Menu tidak ditemukan</h2>
          <p class="mt-1 text-sm text-muted-foreground">Coba kategori atau kata pencarian lain.</p>
        </div>

        <div v-else class="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-4">
          <button
            v-for="product in filteredProducts"
            :key="product.id"
            type="button"
            class="group overflow-hidden rounded-xl border border-border bg-card text-left transition-colors focus-visible:ring-[3px] focus-visible:ring-ring/20"
            :class="isUnavailable(product) ? 'cursor-not-allowed opacity-55' : 'hover:border-foreground/25 hover:bg-secondary/30'"
            :disabled="isUnavailable(product)"
            :aria-label="isUnavailable(product) ? `${product.name} habis` : `Pilih varian ${product.name}`"
            @click="requestVariant(product)"
          >
            <div class="relative flex h-24 items-center px-4" :class="product.image_url ? 'bg-muted' : productTone(product.category_id)">
              <ProductImage
                v-if="product.image_url"
                :src="product.image_url"
                :alt="`Gambar ${product.name}`"
                class="absolute inset-0 size-full"
              />
              <span v-else class="text-2xl font-semibold tracking-[-0.04em]">{{ initials(product.name) }}</span>
              <span class="absolute right-3 top-3 rounded-md border border-white/70 bg-white/90 px-2 py-1 text-[11px] font-medium text-[#2f3437]">
                {{ isUnavailable(product) ? 'Habis' : `Stok ${product.stock}` }}
              </span>
            </div>
            <div class="p-4">
              <p class="text-xs text-muted-foreground">{{ categoryName(product.category_id) }}</p>
              <h2 class="mt-1 min-h-10 text-sm font-semibold leading-5">{{ product.name }}</h2>
              <div class="mt-3 flex items-center justify-between gap-2">
                <p class="text-sm font-semibold">{{ formatCurrency(product.price) }}</p>
                <span v-if="!isUnavailable(product)" class="grid size-8 place-items-center rounded-lg bg-primary text-primary-foreground transition-colors group-hover:bg-primary/85">
                  <PhPlus :size="16" weight="bold" />
                </span>
              </div>
            </div>
          </button>
        </div>
      </section>

      <aside class="flex min-h-[calc(100dvh-4.5rem)] flex-col bg-card md:sticky md:top-[4.5rem] md:max-h-[calc(100dvh-4.5rem)]">
        <div class="border-b border-border px-4 py-5 sm:px-5">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2.5">
              <PhShoppingCartSimple :size="22" />
              <h2 class="text-lg font-semibold tracking-[-0.025em]">Keranjang</h2>
            </div>
            <span class="text-sm text-muted-foreground">{{ cart.itemCount }} item</span>
          </div>

          <div class="mt-5 space-y-4">
            <div class="space-y-2">
              <label for="customer-name" class="text-sm font-medium">Nama pelanggan</label>
              <UiInput id="customer-name" v-model="cart.customerName" maxlength="100" placeholder="Tulis nama pelanggan" />
            </div>
            <fieldset>
              <legend class="mb-2 text-sm font-medium">Tipe pesanan</legend>
              <div class="grid grid-cols-2 rounded-lg bg-secondary p-1">
                <button
                  type="button"
                  class="h-9 rounded-md text-sm font-medium transition-colors focus-visible:ring-[3px] focus-visible:ring-ring/20"
                  :class="cart.orderType === 'dine_in' ? 'bg-card text-foreground' : 'text-muted-foreground hover:text-foreground'"
                  :aria-pressed="cart.orderType === 'dine_in'"
                  @click="cart.orderType = 'dine_in'"
                >
                  Dine-in
                </button>
                <button
                  type="button"
                  class="h-9 rounded-md text-sm font-medium transition-colors focus-visible:ring-[3px] focus-visible:ring-ring/20"
                  :class="cart.orderType === 'takeaway' ? 'bg-card text-foreground' : 'text-muted-foreground hover:text-foreground'"
                  :aria-pressed="cart.orderType === 'takeaway'"
                  @click="cart.orderType = 'takeaway'"
                >
                  Takeaway
                </button>
              </div>
            </fieldset>
          </div>
        </div>

        <div class="min-h-0 flex-1 overflow-y-auto px-4 py-4 sm:px-5">
          <div v-if="cart.items.length === 0" class="flex min-h-52 flex-col items-center justify-center text-center">
            <span class="grid size-12 place-items-center rounded-xl bg-muted text-muted-foreground">
              <PhReceipt :size="25" />
            </span>
            <p class="mt-4 text-sm font-semibold">Keranjang masih kosong</p>
            <p class="mt-1 max-w-48 text-xs leading-5 text-muted-foreground">Pilih menu di sebelah kiri untuk memulai pesanan.</p>
          </div>

          <ul v-else class="space-y-3" aria-label="Item keranjang">
            <li v-for="item in cart.items" :key="`${item.productId}-${item.variant}`" class="rounded-lg border border-border p-3.5">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <p class="truncate text-sm font-semibold">{{ item.name }}</p>
                  <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
                    <span class="inline-flex items-center gap-1 font-medium text-foreground/75">
                      <PhSnowflake v-if="item.variant === 'ice'" :size="13" weight="fill" />
                      <PhFire v-else :size="13" weight="fill" />
                      {{ variantLabel(item.variant) }}
                    </span>
                    <span>{{ formatCurrency(item.unitPrice) }} per item</span>
                  </div>
                </div>
                <button
                  type="button"
                  class="grid size-8 shrink-0 place-items-center rounded-md text-muted-foreground transition-colors hover:bg-[#f4e9e7] hover:text-destructive focus-visible:ring-[3px] focus-visible:ring-ring/20"
                  :aria-label="`Hapus ${item.name} ${variantLabel(item.variant)}`"
                  @click="cart.remove(item.productId, item.variant)"
                >
                  <PhTrash :size="16" />
                </button>
              </div>
              <div class="mt-3 flex items-center justify-between">
                <div class="flex items-center rounded-lg border border-border">
                  <button
                    type="button"
                    class="grid size-9 place-items-center rounded-l-lg transition-colors hover:bg-secondary focus-visible:ring-[3px] focus-visible:ring-ring/20"
                    :aria-label="`Kurangi ${item.name} ${variantLabel(item.variant)}`"
                    @click="cart.setQuantity(item.productId, item.variant, item.quantity - 1)"
                  >
                    <PhMinus :size="15" weight="bold" />
                  </button>
                  <span class="w-9 text-center text-sm font-semibold" aria-live="polite">{{ item.quantity }}</span>
                  <button
                    type="button"
                    class="grid size-9 place-items-center rounded-r-lg transition-colors hover:bg-secondary focus-visible:ring-[3px] focus-visible:ring-ring/20 disabled:opacity-40"
                    :aria-label="`Tambah ${item.name} ${variantLabel(item.variant)}`"
                    :disabled="cart.quantityForProduct(item.productId) >= item.stock"
                    @click="cart.setQuantity(item.productId, item.variant, item.quantity + 1)"
                  >
                    <PhPlus :size="15" weight="bold" />
                  </button>
                </div>
                <p class="text-sm font-semibold">{{ formatCurrency(item.unitPrice * item.quantity) }}</p>
              </div>
            </li>
          </ul>
        </div>

        <div class="border-t border-border px-4 py-4 sm:px-5">
          <div class="flex items-end justify-between">
            <div>
              <p class="text-xs text-muted-foreground">Total pesanan</p>
              <p class="mt-1 text-2xl font-semibold tracking-[-0.035em]">{{ formatCurrency(cart.total) }}</p>
            </div>
            <p class="pb-1 text-xs text-muted-foreground">{{ cart.orderType === 'dine_in' ? 'Dine-in' : 'Takeaway' }}</p>
          </div>
          <p v-if="cart.items.length > 0 && !cart.customerName.trim()" class="mt-3 text-xs text-destructive">
            Isi nama pelanggan sebelum membuka pembayaran.
          </p>
          <UiButton
            size="lg"
            class="mt-4 w-full"
            :disabled="cart.items.length === 0 || !cart.customerName.trim()"
            @click="checkoutOpen = true"
          >
            <PhReceipt :size="19" />
            Lanjut pembayaran
          </UiButton>
        </div>
      </aside>
    </div>

    <CheckoutModal
      :open="checkoutOpen"
      @close="checkoutOpen = false"
      @completed="handleCheckoutCompleted"
    />
    <VariantSelectionDialog
      :open="Boolean(variantProduct)"
      :product="variantProduct"
      @close="closeVariantDialog"
      @select="addToCart"
    />
    <Receipt
      :open="receiptOpen"
      :transaction="lastTransaction"
      @close="receiptOpen = false"
    />
  </main>
</template>
