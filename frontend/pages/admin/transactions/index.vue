<script setup lang="ts">
import {
  PhArrowClockwise,
  PhArrowLeft,
  PhCaretLeft,
  PhCaretRight,
  PhCoffee,
  PhEye,
  PhReceipt,
  PhSignOut,
  PhWarningCircle,
} from "@phosphor-icons/vue";
import TransactionDetailDialog from "~/components/admin/TransactionDetailDialog.vue";
import type {
  PaymentStatus,
  TransactionDetail,
  TransactionListItem,
  TransactionPage,
} from "~/types/api";

definePageMeta({
  layout: "admin",
  middleware: ["auth", "owner"],
});

const pageLimit = 10;
const auth = useAuthStore();
const api = useApi();
const transactions = ref<TransactionListItem[]>([]);
const pagination = ref<TransactionPage["pagination"]>({
  limit: pageLimit,
  offset: 0,
  total: 0,
  has_more: false,
});
const isLoading = ref(true);
const isRefreshing = ref(false);
const loadError = ref("");

const detailOpen = ref(false);
const detailLoading = ref(false);
const detailError = ref("");
const detailID = ref<number | null>(null);
const selectedTransaction = ref<TransactionDetail | null>(null);
const receiptOpen = ref(false);

const currentPage = computed(
  () => Math.floor(pagination.value.offset / pagination.value.limit) + 1,
);
const totalPages = computed(() =>
  Math.max(1, Math.ceil(pagination.value.total / pagination.value.limit)),
);
const visibleStart = computed(() =>
  pagination.value.total === 0 ? 0 : pagination.value.offset + 1,
);
const visibleEnd = computed(() =>
  Math.min(
    pagination.value.offset + transactions.value.length,
    pagination.value.total,
  ),
);
const privilegedRoleLabel = computed(() =>
  auth.user?.role === "admin" ? "Admin" : "Owner",
);

useSeoMeta({
  title: "Riwayat Transaksi | KopiCok",
  description:
    "Periksa seluruh transaksi, item pesanan, status pembayaran, dan kasir KopiCok.",
});

onMounted(() => loadTransactions(0));

async function loadTransactions(
  offset = pagination.value.offset,
  refresh = false,
): Promise<void> {
  if (refresh) isRefreshing.value = true;
  else isLoading.value = true;
  loadError.value = "";

  try {
    const page = await api.request<TransactionPage>(
      `/admin/transactions?limit=${pageLimit}&offset=${offset}`,
    );
    transactions.value = page.data;
    pagination.value = page.pagination;
  } catch (error) {
    loadError.value =
      error instanceof Error
        ? error.message
        : "Riwayat transaksi tidak dapat dimuat. Coba lagi.";
  } finally {
    isLoading.value = false;
    isRefreshing.value = false;
  }
}

async function goToPreviousPage(): Promise<void> {
  if (pagination.value.offset === 0 || isLoading.value) return;
  await loadTransactions(Math.max(0, pagination.value.offset - pageLimit));
  scrollToTable();
}

async function goToNextPage(): Promise<void> {
  if (!pagination.value.has_more || isLoading.value) return;
  await loadTransactions(pagination.value.offset + pageLimit);
  scrollToTable();
}

function scrollToTable(): void {
  if (!import.meta.client) return;
  document
    .querySelector("#transaction-table")
    ?.scrollIntoView({ behavior: "smooth", block: "start" });
}

async function showDetail(transaction: TransactionListItem): Promise<void> {
  detailID.value = transaction.id;
  selectedTransaction.value = null;
  detailError.value = "";
  detailOpen.value = true;
  await loadDetail();
}

async function loadDetail(): Promise<void> {
  if (!detailID.value) return;
  detailLoading.value = true;
  detailError.value = "";
  try {
    selectedTransaction.value = await api.request<TransactionDetail>(
      `/admin/transactions/${detailID.value}`,
    );
  } catch (error) {
    detailError.value =
      error instanceof Error
        ? error.message
        : "Detail transaksi tidak dapat dimuat. Coba lagi.";
  } finally {
    detailLoading.value = false;
  }
}

function closeDetail(): void {
  detailOpen.value = false;
  detailError.value = "";
}

async function openReceipt(): Promise<void> {
  if (!selectedTransaction.value) return;
  detailOpen.value = false;
  await nextTick();
  receiptOpen.value = true;
}

function closeReceipt(): void {
  receiptOpen.value = false;
  selectedTransaction.value = null;
  detailID.value = null;
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format(value);
}

function formatNumber(value: number): string {
  return new Intl.NumberFormat("id-ID").format(value);
}

function formatDateTime(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value || "-";
  return new Intl.DateTimeFormat("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    timeZone: "Asia/Jakarta",
  }).format(date);
}

function statusLabel(status: PaymentStatus): string {
  const labels: Record<PaymentStatus, string> = {
    paid: "Lunas",
    pending: "Menunggu",
    failed: "Gagal",
    expired: "Kedaluwarsa",
    cancelled: "Dibatalkan",
    refunded: "Dikembalikan",
  };
  return labels[status];
}

function statusClass(status: PaymentStatus): string {
  if (status === "paid") return "bg-accent text-accent-foreground";
  if (status === "pending") return "bg-[#fbf3db] text-[#956400]";
  if (status === "refunded") return "bg-[#e1f3fe] text-[#1f6c9f]";
  return "bg-destructive/10 text-destructive";
}
</script>

<template>
  <main class="min-h-[100dvh] px-4 py-4 sm:px-7 sm:py-6 lg:px-10">
    <div class="mx-auto max-w-7xl">
      <section class="py-8 sm:py-10">
        <div
          class="flex flex-col gap-5 md:flex-row md:items-end md:justify-between"
        >
          <div class="max-w-2xl">
            <h1 class="text-3xl font-semibold tracking-[-0.04em] sm:text-4xl">
              Riwayat transaksi
            </h1>
            <p
              class="mt-3 text-sm leading-6 text-muted-foreground sm:text-base"
            >
              Periksa status pembayaran, kasir yang melayani, dan snapshot item
              setiap pesanan.
            </p>
          </div>
          <UiButton
            variant="outline"
            :disabled="isLoading || isRefreshing"
            @click="loadTransactions(pagination.offset, true)"
          >
            <PhArrowClockwise
              :size="18"
              :class="{ 'animate-spin': isRefreshing }"
            />
            Segarkan
          </UiButton>
        </div>

        <div
          v-if="loadError"
          role="alert"
          class="mt-6 flex flex-col gap-3 rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm sm:flex-row sm:items-center sm:justify-between"
        >
          <div class="flex items-start gap-2.5 text-destructive">
            <PhWarningCircle :size="18" class="mt-0.5 shrink-0" />
            <p>{{ loadError }}</p>
          </div>
          <UiButton
            variant="outline"
            size="sm"
            @click="loadTransactions(pagination.offset)"
            >Coba lagi</UiButton
          >
        </div>

        <section
          id="transaction-table"
          class="mt-8 scroll-mt-4 overflow-hidden rounded-xl border border-border bg-card"
          aria-labelledby="transaction-table-title"
        >
          <div
            class="flex flex-col gap-2 border-b border-border px-5 py-5 sm:flex-row sm:items-end sm:justify-between sm:px-6"
          >
            <div>
              <h2
                id="transaction-table-title"
                class="text-xl font-semibold tracking-[-0.03em]"
              >
                Daftar transaksi
              </h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Urutan terbaru berdasarkan waktu transaksi.
              </p>
            </div>
            <p
              v-if="!isLoading"
              class="text-xs text-muted-foreground"
              aria-live="polite"
            >
              {{ visibleStart }}–{{ visibleEnd }} dari
              {{ formatNumber(pagination.total) }} transaksi
            </p>
          </div>

          <div
            v-if="isLoading"
            aria-label="Memuat riwayat transaksi"
            aria-busy="true"
          >
            <div
              v-for="index in 6"
              :key="index"
              class="grid grid-cols-[1.2fr_1fr_0.8fr] gap-5 border-b border-border px-5 py-5 last:border-b-0 sm:px-6"
            >
              <div class="h-4 animate-pulse rounded bg-secondary" />
              <div class="h-4 animate-pulse rounded bg-secondary" />
              <div class="h-4 animate-pulse rounded bg-secondary" />
            </div>
          </div>

          <div
            v-else-if="!loadError && transactions.length === 0"
            class="px-5 py-16 text-center sm:px-6"
          >
            <PhReceipt :size="30" class="mx-auto text-muted-foreground" />
            <h2 class="mt-3 font-semibold">Belum ada transaksi</h2>
            <p
              class="mx-auto mt-1 max-w-md text-sm leading-6 text-muted-foreground"
            >
              Transaksi dari halaman kasir akan muncul di sini setelah checkout
              berhasil dibuat.
            </p>
            <UiButton class="mt-5" variant="outline" @click="navigateTo('/pos')"
              >Buka Point of Sale</UiButton
            >
          </div>

          <template v-else-if="!loadError">
            <div class="hidden overflow-x-auto md:block">
              <table class="w-full min-w-[940px] border-collapse text-left">
                <caption class="sr-only">
                  Riwayat seluruh transaksi KopiCok
                </caption>
                <thead>
                  <tr
                    class="border-b border-border bg-secondary/40 text-xs text-muted-foreground"
                  >
                    <th class="px-6 py-3 font-medium">Order ID</th>
                    <th class="px-4 py-3 font-medium">Waktu</th>
                    <th class="px-4 py-3 font-medium">Pelanggan</th>
                    <th class="px-4 py-3 font-medium">Kasir</th>
                    <th class="px-4 py-3 font-medium">Status</th>
                    <th class="px-4 py-3 text-right font-medium">Total</th>
                    <th class="px-6 py-3 text-right font-medium">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="transaction in transactions"
                    :key="transaction.id"
                    class="border-b border-border last:border-b-0 hover:bg-secondary/25"
                  >
                    <td class="px-6 py-4">
                      <p
                        class="max-w-52 truncate font-mono text-xs font-semibold"
                        :title="transaction.order_id"
                      >
                        {{ transaction.order_id }}
                      </p>
                    </td>
                    <td class="px-4 py-4 text-sm text-muted-foreground">
                      {{ formatDateTime(transaction.transaction_time) }}
                    </td>
                    <td class="max-w-48 px-4 py-4 text-sm font-medium">
                      <p class="truncate" :title="transaction.customer_name">
                        {{ transaction.customer_name }}
                      </p>
                    </td>
                    <td
                      class="max-w-44 px-4 py-4 text-sm text-muted-foreground"
                    >
                      <p class="truncate" :title="transaction.cashier_name">
                        {{ transaction.cashier_name }}
                      </p>
                    </td>
                    <td class="px-4 py-4">
                      <span
                        class="inline-flex rounded-full px-2.5 py-1 text-xs font-semibold"
                        :class="statusClass(transaction.payment_status)"
                      >
                        {{ statusLabel(transaction.payment_status) }}
                      </span>
                    </td>
                    <td
                      class="px-4 py-4 text-right text-sm font-semibold tabular-nums"
                    >
                      {{ formatCurrency(transaction.total_amount) }}
                    </td>
                    <td class="px-6 py-4 text-right">
                      <UiButton
                        variant="outline"
                        size="sm"
                        @click="showDetail(transaction)"
                      >
                        <PhEye :size="16" />
                        Detail
                      </UiButton>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div class="divide-y divide-border md:hidden">
              <article
                v-for="transaction in transactions"
                :key="transaction.id"
                class="px-5 py-5"
              >
                <div class="flex items-start justify-between gap-4">
                  <div class="min-w-0">
                    <p
                      class="truncate font-mono text-xs font-semibold"
                      :title="transaction.order_id"
                    >
                      {{ transaction.order_id }}
                    </p>
                    <p class="mt-1 text-xs text-muted-foreground">
                      {{ formatDateTime(transaction.transaction_time) }}
                    </p>
                  </div>
                  <span
                    class="shrink-0 rounded-full px-2.5 py-1 text-xs font-semibold"
                    :class="statusClass(transaction.payment_status)"
                  >
                    {{ statusLabel(transaction.payment_status) }}
                  </span>
                </div>
                <dl class="mt-4 grid grid-cols-2 gap-x-5 gap-y-3 text-sm">
                  <div>
                    <dt class="text-xs text-muted-foreground">Pelanggan</dt>
                    <dd class="mt-1 truncate font-medium">
                      {{ transaction.customer_name }}
                    </dd>
                  </div>
                  <div>
                    <dt class="text-xs text-muted-foreground">Kasir</dt>
                    <dd class="mt-1 truncate font-medium">
                      {{ transaction.cashier_name }}
                    </dd>
                  </div>
                </dl>
                <div
                  class="mt-5 flex items-center justify-between gap-4 border-t border-border pt-4"
                >
                  <p class="font-semibold tabular-nums">
                    {{ formatCurrency(transaction.total_amount) }}
                  </p>
                  <UiButton
                    variant="outline"
                    size="sm"
                    @click="showDetail(transaction)"
                  >
                    <PhEye :size="16" />
                    Detail
                  </UiButton>
                </div>
              </article>
            </div>

            <nav
              class="flex flex-col gap-3 border-t border-border px-5 py-4 sm:flex-row sm:items-center sm:justify-between sm:px-6"
              aria-label="Pagination riwayat transaksi"
            >
              <p class="text-xs text-muted-foreground">
                Halaman {{ currentPage }} dari {{ totalPages }}
              </p>
              <div class="grid grid-cols-2 gap-2 sm:flex">
                <UiButton
                  variant="outline"
                  size="sm"
                  :disabled="pagination.offset === 0 || isLoading"
                  @click="goToPreviousPage"
                >
                  <PhCaretLeft :size="16" weight="bold" />
                  Sebelumnya
                </UiButton>
                <UiButton
                  variant="outline"
                  size="sm"
                  :disabled="!pagination.has_more || isLoading"
                  @click="goToNextPage"
                >
                  Berikutnya
                  <PhCaretRight :size="16" weight="bold" />
                </UiButton>
              </div>
            </nav>
          </template>
        </section>
      </section>
    </div>

    <TransactionDetailDialog
      :open="detailOpen"
      :transaction="selectedTransaction"
      :loading="detailLoading"
      :error="detailError"
      @close="closeDetail"
      @retry="loadDetail"
      @print="openReceipt"
    />
    <Receipt
      :open="receiptOpen"
      :transaction="selectedTransaction"
      @close="closeReceipt"
    />
  </main>
</template>
