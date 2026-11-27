<script setup lang="ts">
import {
  PhArrowClockwise,
  PhCheckCircle,
  PhCircleNotch,
  PhCoffee,
  PhFire,
  PhMagnifyingGlass,
  PhMinus,
  PhPlus,
  PhPrinter,
  PhReceipt,
  PhShoppingCartSimple,
  PhSignOut,
  PhSnowflake,
  PhSquaresFour,
  PhTrash,
  PhWarningCircle,
  PhWifiHigh,
  PhWifiSlash,
  PhX,
} from "@phosphor-icons/vue";
import ProductImage from "~/components/ProductImage.vue";
import VariantSelectionDialog from "~/components/pos/VariantSelectionDialog.vue";
import type {
  Category,
  OrderVariant,
  PaymentStatusEvent,
  Product,
  TransactionDetail,
} from "~/types/api";

definePageMeta({ middleware: "auth" });

const auth = useAuthStore();
const cart = useCartStore();
const api = useApi();
const paymentSocket = usePaymentStatusSocket();

const categories = ref<Category[]>([]);
const products = ref<Product[]>([]);
const selectedCategory = ref<number | "all">("all");
const searchQuery = ref("");
const isLoading = ref(true);
const loadError = ref("");
const cartNotice = ref("");
const variantProduct = ref<Product | null>(null);
const checkoutOpen = ref(false);
const receiptOpen = ref(false);
const lastTransaction = ref<TransactionDetail | null>(null);

const roleLabels: Record<string, string> = { admin: "Admin", owner: "Owner" };
const fallbackTones = [
  "bg-[#E2D6C6]/55 text-[#232B20]",
  "bg-[#CFD4C8]/65 text-[#232B20]",
  "bg-[#DFC9B4]/60 text-[#232B20]",
  "bg-[#D4C7BD]/60 text-[#232B20]",
];

const canAccessDashboard = computed(() => auth.hasAnyRole("admin", "owner"));
const currentRoleLabel = computed(
  () => roleLabels[auth.user?.role ?? ""] ?? "Kasir",
);

const filteredProducts = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase("id-ID");
  return products.value.filter((product) => {
    const matchCategory =
      selectedCategory.value === "all" ||
      product.category_id === selectedCategory.value;
    const matchSearch =
      !query || product.name.toLocaleLowerCase("id-ID").includes(query);
    return matchCategory && matchSearch;
  });
});

const paymentConnectionLabel = computed(() => {
  const labels: Record<string, string> = {
    connected: "Terhubung · Menunggu konfirmasi Midtrans",
    connecting: "Menghubungkan status pembayaran...",
    reconnecting: `Menyambungkan ulang (${paymentSocket.reconnectAttempt.value}/4)...`,
    error:
      paymentSocket.errorMessage.value ||
      "Status otomatis belum dapat tersambung.",
  };
  return (
    labels[paymentSocket.state.value] ?? "Status pembayaran otomatis siap."
  );
});

const paymentNotice = computed(() => {
  const trx = lastTransaction.value;
  if (!trx) return null;

  if (trx.payment_status === "paid") {
    return {
      tone: "border-[#232B20]/25 bg-[#E2D6C6]/35 text-[#232B20]",
      title: "Pembayaran Berhasil / Lunas",
      description:
        trx.payment_method === "cash"
          ? "Pembayaran tunai sudah tercatat lunas."
          : "Midtrans telah mengonfirmasi pembayaran pelanggan.",
    };
  }

  if (trx.payment_status === "pending") {
    return {
      tone: "border-amber-800/25 bg-amber-50 text-amber-950",
      title: "Menunggu pembayaran pelanggan",
      description:
        "Halaman ini akan berubah otomatis setelah Midtrans mengonfirmasi pembayaran.",
    };
  }

  const failedTitles: Record<string, string> = {
    expired: "Waktu pembayaran berakhir",
    cancelled: "Pembayaran dibatalkan",
    refunded: "Pembayaran dikembalikan",
  };

  return {
    tone: "border-red-800/25 bg-red-50 text-red-900",
    title: failedTitles[trx.payment_status] ?? "Pembayaran belum berhasil",
    description:
      "Periksa pembayaran di Midtrans sebelum meminta pelanggan mencoba kembali.",
  };
});

onMounted(loadMenu);

useSeoMeta({
  title: "Point of Sale | KopiCok",
  description: "Layar kasir utama KopiCok.",
});

async function loadMenu(): Promise<void> {
  isLoading.value = true;
  loadError.value = "";
  try {
    const [categoryData, productData] = await Promise.all([
      api.request<Category[]>("/categories", { method: "GET" }),
      api.request<Product[]>("/products", { method: "GET" }),
    ]);
    categories.value = categoryData;
    products.value = productData;
    cart.syncProducts(productData);
  } catch (error) {
    loadError.value =
      error instanceof Error
        ? error.message
        : "Menu tidak dapat dimuat. Coba lagi.";
  } finally {
    isLoading.value = false;
  }
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format(value);
}

function categoryName(categoryId: number): string {
  return categories.value.find((c) => c.id === categoryId)?.name ?? "Menu";
}

function initials(value: string): string {
  return value
    .split(/\s+/)
    .slice(0, 2)
    .map((p) => p.charAt(0))
    .join("")
    .toLocaleUpperCase("id-ID");
}

function isUnavailable(product: Product): boolean {
  return product.stock <= 0 || product.availability_status === "sold_out";
}

function requestVariant(product: Product): void {
  cartNotice.value = "";
  variantProduct.value = product;
}

function addToCart(variant: OrderVariant): void {
  const product = variantProduct.value;
  if (!product) return;
  if (!cart.add(product, variant)) {
    cartNotice.value = isUnavailable(product)
      ? `${product.name} sedang habis.`
      : `Jumlah ${product.name} sudah mencapai stok tersedia.`;
    window.setTimeout(() => {
      cartNotice.value = "";
    }, 3000);
  }
  variantProduct.value = null;
}

async function handleCheckoutCompleted(
  transaction: TransactionDetail,
): Promise<void> {
  paymentSocket.disconnect();
  checkoutOpen.value = false;
  receiptOpen.value = false;
  lastTransaction.value = transaction;

  if (
    transaction.payment_status === "pending" &&
    transaction.midtrans_order_id
  ) {
    paymentSocket.connect(
      transaction.midtrans_order_id,
      handlePaymentStatusEvent,
    );
  } else if (transaction.payment_status === "paid") {
    receiptOpen.value = true;
  }
  await loadMenu();
}

function handlePaymentStatusEvent(event: PaymentStatusEvent): void {
  const trx = lastTransaction.value;
  if (!trx || trx.midtrans_order_id !== event.order_id) return;
  lastTransaction.value = { ...trx, payment_status: event.payment_status };
  if (
    event.transaction_status === "settlement" ||
    event.payment_status === "paid"
  ) {
    receiptOpen.value = true;
  }
}

function dismissLastTransaction(): void {
  paymentSocket.disconnect();
  receiptOpen.value = false;
  lastTransaction.value = null;
}

async function logout(): Promise<void> {
  paymentSocket.disconnect();
  receiptOpen.value = false;
  cart.clear();
  await auth.logout();
}
</script>

<template>
  <main class="min-h-[100dvh] bg-white text-[#232B20] antialiased">
    <header
      class="sticky top-0 z-30 flex h-[4.5rem] items-center justify-between border-b border-[#E2D6C6]/15 bg-[#232B20] px-4 text-[#E2D6C6] sm:px-6"
    >
      <div class="flex items-center gap-3">
        <span
          class="grid size-10 place-items-center rounded-lg bg-[#E2D6C6] text-[#232B20]"
        >
          <PhCoffee :size="22" weight="fill" />
        </span>
        <div>
          <p class="font-semibold tracking-[-0.025em]">KopiCok POS</p>
          <p class="text-xs text-[#E2D6C6]/65">
            {{ auth.user?.name }} · {{ currentRoleLabel }}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-1.5">
        <NuxtLink
          v-if="canAccessDashboard"
          to="/dashboard"
          class="inline-flex h-10 items-center gap-2 rounded-lg px-3 text-sm font-medium text-[#E2D6C6] transition-colors hover:bg-[#E2D6C6]/15"
        >
          <PhSquaresFour :size="18" />
          <span class="hidden sm:inline">Dashboard</span>
        </NuxtLink>
        <button
          type="button"
          aria-label="Keluar dari akun"
          class="grid size-10 place-items-center rounded-lg text-[#E2D6C6]/80 transition-colors hover:bg-red-500/20 hover:text-red-200"
          @click="logout"
        >
          <PhSignOut :size="20" />
        </button>
      </div>
    </header>

    <div
      class="mx-auto grid max-w-[1600px] md:grid-cols-[minmax(0,1fr)_22rem] lg:grid-cols-[minmax(0,1fr)_25rem]"
    >
      <section class="min-w-0 px-4 py-5 sm:px-6 md:py-6 lg:px-8">
        <div
          class="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between"
        >
          <div>
            <p class="text-sm font-medium text-[#232B20]/60">Menu hari ini</p>
            <h1
              class="mt-1 text-3xl font-semibold tracking-[-0.04em] text-[#232B20]"
            >
              Pilih pesanan
            </h1>
          </div>
          <div class="relative w-full lg:max-w-xs">
            <PhMagnifyingGlass
              :size="19"
              class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-[#232B20]/45"
            />
            <UiInput
              v-model="searchQuery"
              type="search"
              placeholder="Cari nama menu"
              aria-label="Cari nama menu"
              class="border-[#232B20]/20 bg-white pl-10 text-[#232B20] placeholder:text-[#232B20]/45 focus-visible:border-[#232B20] focus-visible:ring-[#232B20]/15"
            />
          </div>
        </div>

        <div
          class="mt-5 flex gap-2 overflow-x-auto pb-1"
          aria-label="Filter kategori"
        >
          <button
            type="button"
            class="h-10 shrink-0 rounded-lg border px-4 text-sm font-medium transition-colors"
            :class="
              selectedCategory === 'all'
                ? 'border-[#232B20] bg-[#232B20] text-[#E2D6C6]'
                : 'border-[#232B20]/15 bg-white text-[#232B20] hover:bg-[#E2D6C6]/35'
            "
            :aria-pressed="selectedCategory === 'all'"
            @click="selectedCategory = 'all'"
          >
            Semua
          </button>
          <button
            v-for="category in categories"
            :key="category.id"
            type="button"
            class="h-10 shrink-0 rounded-lg border px-4 text-sm font-medium transition-colors"
            :class="
              selectedCategory === category.id
                ? 'border-[#232B20] bg-[#232B20] text-[#E2D6C6]'
                : 'border-[#232B20]/15 bg-white text-[#232B20] hover:bg-[#E2D6C6]/35'
            "
            :aria-pressed="selectedCategory === category.id"
            @click="selectedCategory = category.id"
          >
            {{ category.name }}
          </button>
        </div>

        <div
          v-if="lastTransaction && paymentNotice"
          class="mt-5 flex items-start justify-between gap-4 rounded-xl border px-4 py-4"
          :class="paymentNotice.tone"
          role="status"
          aria-live="polite"
        >
          <div class="flex gap-3">
            <PhCheckCircle
              v-if="lastTransaction.payment_status === 'paid'"
              :size="22"
              class="mt-0.5 shrink-0 text-[#232B20]"
              weight="fill"
            />
            <PhCircleNotch
              v-else-if="lastTransaction.payment_status === 'pending'"
              :size="22"
              class="mt-0.5 shrink-0 animate-spin"
            />
            <PhWarningCircle
              v-else
              :size="22"
              class="mt-0.5 shrink-0"
              weight="fill"
            />
            <div class="min-w-0">
              <p class="text-sm font-semibold">{{ paymentNotice.title }}</p>
              <p class="mt-0.5 break-words text-xs leading-5">
                {{ paymentNotice.description }}
              </p>
              <p class="mt-1 break-all text-xs opacity-75">
                Transaksi {{ lastTransaction.transaction_number }}
              </p>
              <div
                v-if="lastTransaction.payment_status === 'pending'"
                class="mt-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs font-medium"
              >
                <PhWifiHigh
                  v-if="paymentSocket.state.value === 'connected'"
                  :size="16"
                  weight="bold"
                />
                <PhWifiSlash
                  v-else-if="paymentSocket.state.value === 'error'"
                  :size="16"
                  weight="bold"
                />
                <PhCircleNotch v-else :size="16" class="animate-spin" />
                <span>{{ paymentConnectionLabel }}</span>
                <button
                  v-if="paymentSocket.state.value === 'error'"
                  type="button"
                  class="font-semibold underline underline-offset-4"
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
                class="mt-2 inline-block text-xs font-semibold underline underline-offset-4"
              >
                Buka kembali pembayaran
              </a>
              <button
                v-if="lastTransaction.payment_status === 'paid'"
                type="button"
                class="mt-2 inline-flex items-center gap-1.5 text-xs font-semibold underline underline-offset-4"
                @click="receiptOpen = true"
              >
                <PhPrinter :size="15" weight="bold" />
                Cetak struk
              </button>
            </div>
          </div>
          <button
            type="button"
            aria-label="Tutup notifikasi"
            class="shrink-0 rounded-md p-1 hover:bg-[#232B20]/10"
            @click="dismissLastTransaction"
          >
            <PhX :size="17" />
          </button>
        </div>

        <div
          v-if="cartNotice"
          class="mt-5 rounded-lg border border-amber-800/25 bg-amber-50 px-4 py-3 text-sm text-amber-950"
          role="status"
        >
          {{ cartNotice }}
        </div>

        <div
          v-if="isLoading"
          class="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-4"
          aria-label="Memuat menu"
        >
          <div
            v-for="index in 8"
            :key="index"
            class="overflow-hidden rounded-xl border border-[#232B20]/15 bg-white"
          >
            <div class="h-24 animate-pulse bg-[#E2D6C6]/40" />
            <div class="space-y-3 p-4">
              <div class="h-3 w-16 animate-pulse rounded bg-[#E2D6C6]/50" />
              <div class="h-5 w-3/4 animate-pulse rounded bg-[#E2D6C6]/50" />
              <div class="h-4 w-1/2 animate-pulse rounded bg-[#E2D6C6]/50" />
            </div>
          </div>
        </div>

        <div
          v-else-if="loadError"
          class="mt-6 flex min-h-72 flex-col items-center justify-center rounded-xl border border-dashed border-[#232B20]/25 bg-white px-6 text-center"
        >
          <PhArrowClockwise :size="30" class="text-[#232B20]/60" />
          <h2 class="mt-4 font-semibold">Menu belum dapat dimuat</h2>
          <p class="mt-1 max-w-sm text-sm leading-6 text-[#232B20]/65">
            {{ loadError }}
          </p>
          <UiButton
            class="mt-5 bg-[#232B20] text-[#E2D6C6] hover:bg-[#232B20]/90"
            @click="loadMenu"
          >
            <PhArrowClockwise :size="17" />
            Coba lagi
          </UiButton>
        </div>

        <div
          v-else-if="filteredProducts.length === 0"
          class="mt-6 flex min-h-72 flex-col items-center justify-center rounded-xl border border-dashed border-[#232B20]/25 bg-white px-6 text-center"
        >
          <PhCoffee :size="32" class="text-[#232B20]/60" />
          <h2 class="mt-4 font-semibold">Menu tidak ditemukan</h2>
          <p class="mt-1 text-sm text-[#232B20]/65">
            Coba kategori atau kata pencarian lain.
          </p>
        </div>

        <div
          v-else
          class="mt-6 grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-4"
        >
          <button
            v-for="product in filteredProducts"
            :key="product.id"
            type="button"
            class="group overflow-hidden rounded-xl border border-[#232B20]/15 bg-white text-left transition-all"
            :class="
              isUnavailable(product)
                ? 'cursor-not-allowed opacity-55'
                : 'hover:-translate-y-0.5 hover:border-[#232B20]/40 hover:shadow-sm'
            "
            :disabled="isUnavailable(product)"
            :aria-label="
              isUnavailable(product)
                ? `${product.name} habis`
                : `Pilih varian ${product.name}`
            "
            @click="requestVariant(product)"
          >
            <div
              class="relative flex h-24 items-center px-4"
              :class="
                product.image_url
                  ? 'bg-[#E2D6C6]/25'
                  : fallbackTones[
                      Math.abs(product.category_id) % fallbackTones.length
                    ]
              "
            >
              <ProductImage
                v-if="product.image_url"
                :src="product.image_url"
                :alt="`Gambar ${product.name}`"
                class="absolute inset-0 size-full"
              />
              <span v-else class="text-2xl font-semibold tracking-[-0.04em]">{{
                initials(product.name)
              }}</span>
              <span
                class="absolute right-3 top-3 rounded-md px-2 py-1 text-[11px] font-medium"
                :class="
                  isUnavailable(product)
                    ? 'bg-red-900 text-white'
                    : 'bg-[#232B20] text-[#E2D6C6]'
                "
              >
                {{ isUnavailable(product) ? "Habis" : `Stok ${product.stock}` }}
              </span>
            </div>
            <div class="p-4">
              <p class="text-xs text-[#232B20]/55">
                {{ categoryName(product.category_id) }}
              </p>
              <h2
                class="mt-1 min-h-10 text-sm font-semibold leading-5 text-[#232B20]"
              >
                {{ product.name }}
              </h2>
              <div class="mt-3 flex items-center justify-between gap-2">
                <p class="text-sm font-semibold tabular-nums text-[#232B20]">
                  {{ formatCurrency(product.price) }}
                </p>
                <span
                  v-if="!isUnavailable(product)"
                  class="grid size-8 place-items-center rounded-lg bg-[#232B20] text-[#E2D6C6] transition-colors group-hover:bg-[#232B20]/85"
                >
                  <PhPlus :size="16" weight="bold" />
                </span>
              </div>
            </div>
          </button>
        </div>
      </section>

      <aside
        class="flex min-h-[calc(100dvh-4.5rem)] flex-col border-t border-[#232B20]/15 bg-white md:sticky md:top-[4.5rem] md:max-h-[calc(100dvh-4.5rem)] md:border-l md:border-t-0"
      >
        <div class="border-b border-[#232B20]/15 px-4 py-5 sm:px-5">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2.5">
              <PhShoppingCartSimple :size="22" class="text-[#232B20]" />
              <h2 class="text-lg font-semibold tracking-[-0.025em]">
                Keranjang
              </h2>
            </div>
            <span class="text-sm tabular-nums text-[#232B20]/60"
              >{{ cart.itemCount }} item</span
            >
          </div>

          <div class="mt-5 space-y-4">
            <div class="space-y-2">
              <label for="customer-name" class="text-sm font-medium"
                >Nama pelanggan</label
              >
              <UiInput
                id="customer-name"
                v-model="cart.customerName"
                maxlength="100"
                placeholder="Tulis nama pelanggan"
                class="border-[#232B20]/20 bg-white text-[#232B20] placeholder:text-[#232B20]/45 focus-visible:border-[#232B20] focus-visible:ring-[#232B20]/15"
              />
            </div>
            <fieldset>
              <legend class="mb-2 text-sm font-medium">Tipe pesanan</legend>
              <div class="grid grid-cols-2 rounded-lg bg-[#E2D6C6]/50 p-1">
                <button
                  type="button"
                  class="h-9 rounded-md text-sm font-medium transition-colors"
                  :class="
                    cart.orderType === 'dine_in'
                      ? 'bg-[#232B20] text-[#E2D6C6]'
                      : 'text-[#232B20]/70 hover:text-[#232B20]'
                  "
                  :aria-pressed="cart.orderType === 'dine_in'"
                  @click="cart.orderType = 'dine_in'"
                >
                  Dine-in
                </button>
                <button
                  type="button"
                  class="h-9 rounded-md text-sm font-medium transition-colors"
                  :class="
                    cart.orderType === 'takeaway'
                      ? 'bg-[#232B20] text-[#E2D6C6]'
                      : 'text-[#232B20]/70 hover:text-[#232B20]'
                  "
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
          <div
            v-if="cart.items.length === 0"
            class="flex min-h-52 flex-col items-center justify-center text-center"
          >
            <span
              class="grid size-12 place-items-center rounded-xl bg-[#E2D6C6]/45 text-[#232B20]/75"
            >
              <PhReceipt :size="25" />
            </span>
            <p class="mt-4 text-sm font-semibold">Keranjang masih kosong</p>
            <p class="mt-1 max-w-48 text-xs leading-5 text-[#232B20]/60">
              Pilih menu di sebelah kiri untuk memulai pesanan.
            </p>
          </div>

          <ul v-else class="space-y-3" aria-label="Item keranjang">
            <li
              v-for="item in cart.items"
              :key="`${item.productId}-${item.variant}`"
              class="rounded-lg border border-[#232B20]/15 bg-white p-3.5"
            >
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <p class="truncate text-sm font-semibold">{{ item.name }}</p>
                  <div
                    class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-[#232B20]/60"
                  >
                    <span
                      class="inline-flex items-center gap-1 font-medium text-[#232B20]"
                    >
                      <PhSnowflake
                        v-if="item.variant === 'ice'"
                        :size="13"
                        weight="fill"
                      />
                      <PhFire v-else :size="13" weight="fill" />
                      {{ item.variant === "ice" ? "Ice" : "Hot" }}
                    </span>
                    <span class="tabular-nums"
                      >{{ formatCurrency(item.unitPrice) }} per item</span
                    >
                  </div>
                </div>
                <button
                  type="button"
                  class="grid size-8 shrink-0 place-items-center rounded-md text-[#232B20]/50 transition-colors hover:bg-red-900/10 hover:text-red-700"
                  :aria-label="`Hapus ${item.name} ${item.variant}`"
                  @click="cart.remove(item.productId, item.variant)"
                >
                  <PhTrash :size="16" />
                </button>
              </div>
              <div class="mt-3 flex items-center justify-between">
                <div
                  class="flex items-center rounded-lg border border-[#232B20]/20 bg-white"
                >
                  <button
                    type="button"
                    class="grid size-9 place-items-center rounded-l-lg transition-colors hover:bg-[#E2D6C6]/40"
                    :aria-label="`Kurangi ${item.name}`"
                    @click="
                      cart.setQuantity(
                        item.productId,
                        item.variant,
                        item.quantity - 1,
                      )
                    "
                  >
                    <PhMinus :size="15" weight="bold" />
                  </button>
                  <span
                    class="w-9 text-center text-sm font-semibold tabular-nums"
                    aria-live="polite"
                    >{{ item.quantity }}</span
                  >
                  <button
                    type="button"
                    class="grid size-9 place-items-center rounded-r-lg transition-colors hover:bg-[#E2D6C6]/40 disabled:opacity-40"
                    :aria-label="`Tambah ${item.name}`"
                    :disabled="
                      cart.quantityForProduct(item.productId) >= item.stock
                    "
                    @click="
                      cart.setQuantity(
                        item.productId,
                        item.variant,
                        item.quantity + 1,
                      )
                    "
                  >
                    <PhPlus :size="15" weight="bold" />
                  </button>
                </div>
                <p class="text-sm font-semibold tabular-nums">
                  {{ formatCurrency(item.unitPrice * item.quantity) }}
                </p>
              </div>
            </li>
          </ul>
        </div>

        <div class="border-t border-[#232B20]/15 px-4 py-4 sm:px-5">
          <div class="flex items-end justify-between">
            <div>
              <p class="text-xs text-[#232B20]/60">Total pesanan</p>
              <p
                class="mt-1 text-2xl font-semibold tracking-[-0.035em] tabular-nums"
              >
                {{ formatCurrency(cart.total) }}
              </p>
            </div>
            <p class="pb-1 text-xs font-medium text-[#232B20]/60">
              {{ cart.orderType === "dine_in" ? "Dine-in" : "Takeaway" }}
            </p>
          </div>
          <p
            v-if="cart.items.length > 0 && !cart.customerName.trim()"
            class="mt-3 text-xs text-red-700"
          >
            Isi nama pelanggan sebelum membuka pembayaran.
          </p>
          <UiButton
            size="lg"
            class="mt-4 w-full bg-[#232B20] text-[#E2D6C6] hover:bg-[#232B20]/90 disabled:bg-[#232B20]/20 disabled:text-[#232B20]/45"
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
      @close="variantProduct = null"
      @select="addToCart"
    />
    <Receipt
      :open="receiptOpen"
      :transaction="lastTransaction"
      @close="receiptOpen = false"
    />
  </main>
</template>
