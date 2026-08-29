<script setup lang="ts">
import {
  PhArrowClockwise,
  PhChartLineUp,
  PhCoffee,
  PhPackage,
  PhReceipt,
  PhSignOut,
  PhTrendUp,
  PhUsersThree,
} from '@phosphor-icons/vue'
import type { AnalyticsPeriod, AnalyticsSummary } from '~/types/api'

definePageMeta({ middleware: 'owner' })

const auth = useAuthStore()
const api = useApi()
const analytics = ref<AnalyticsSummary | null>(null)
const isLoading = ref(true)
const isRefreshing = ref(false)
const loadError = ref('')
const updatedAt = ref<Date | null>(null)

const privilegedRoleLabel = computed(() => auth.user?.role === 'admin' ? 'Admin' : 'Owner')
const periodRows = computed<Array<{ label: string, value: AnalyticsPeriod }>>(() => {
  if (!analytics.value) return []
  return [
    { label: 'Hari ini', value: analytics.value.periods.today },
    { label: 'Minggu ini', value: analytics.value.periods.this_week },
    { label: 'Bulan ini', value: analytics.value.periods.this_month },
  ]
})
const updatedAtLabel = computed(() => {
  if (!updatedAt.value) return ''
  return new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    timeZone: 'Asia/Jakarta',
  }).format(updatedAt.value)
})
const sevenDayRevenue = computed(() => analytics.value?.revenue_last_7_days
  .reduce((total, day) => total + day.revenue, 0) ?? 0)
const hasRevenueTrend = computed(() => sevenDayRevenue.value > 0)

useSeoMeta({
  title: 'Laporan Penjualan | KopiCok',
  description: 'Ringkasan pendapatan, transaksi lunas, dan menu terlaris KopiCok.',
})

onMounted(() => loadAnalytics())

async function loadAnalytics(refresh = false): Promise<void> {
  if (refresh) isRefreshing.value = true
  else isLoading.value = true
  loadError.value = ''

  try {
    analytics.value = await api.request<AnalyticsSummary>('/admin/analytics')
    updatedAt.value = new Date()
  }
  catch (error) {
    loadError.value = error instanceof Error
      ? error.message
      : 'Laporan penjualan tidak dapat dimuat. Coba lagi.'
  }
  finally {
    isLoading.value = false
    isRefreshing.value = false
  }
}

function formatCurrency(value: number): string {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(value)
}

function formatNumber(value: number): string {
  return new Intl.NumberFormat('id-ID').format(value)
}
</script>

<template>
  <main class="min-h-[100dvh] px-4 py-4 sm:px-7 sm:py-6 lg:px-10">
    <div class="mx-auto max-w-7xl">
      <header class="flex flex-wrap items-center justify-between gap-4 border-b border-border pb-5">
        <div class="flex items-center gap-3">
          <span class="grid size-10 place-items-center rounded-lg bg-primary text-primary-foreground">
            <PhCoffee :size="22" weight="fill" />
          </span>
          <div>
            <p class="font-semibold tracking-[-0.02em]">KopiCok</p>
            <p class="text-xs text-muted-foreground">Dashboard {{ privilegedRoleLabel }}</p>
          </div>
        </div>
        <div class="flex items-center gap-1">
          <UiButton
            variant="ghost"
            size="sm"
            :disabled="isLoading || isRefreshing"
            aria-label="Muat ulang laporan penjualan"
            @click="loadAnalytics(true)"
          >
            <PhArrowClockwise :size="17" :class="{ 'animate-spin': isRefreshing }" />
            Segarkan
          </UiButton>
          <UiButton variant="ghost" size="sm" @click="auth.logout()">
            <PhSignOut :size="17" />
            Keluar
          </UiButton>
        </div>
      </header>

      <section class="py-8 sm:py-10">
        <div class="flex flex-col gap-5 md:flex-row md:items-end md:justify-between">
          <div class="max-w-2xl">
            <h1 class="text-3xl font-semibold tracking-[-0.04em] sm:text-4xl">Laporan penjualan</h1>
            <p class="mt-3 text-sm leading-6 text-muted-foreground sm:text-base">
              Pantau pendapatan dan menu yang paling diminati dari transaksi yang sudah lunas.
            </p>
          </div>
          <p v-if="updatedAtLabel" class="text-xs text-muted-foreground" aria-live="polite">
            Terakhir diperbarui {{ updatedAtLabel }} WIB
          </p>
        </div>

        <div
          v-if="loadError"
          role="alert"
          class="mt-6 flex flex-col gap-3 rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3 text-sm sm:flex-row sm:items-center sm:justify-between"
        >
          <p class="text-destructive">{{ loadError }}</p>
          <UiButton variant="outline" size="sm" @click="loadAnalytics()">
            Coba lagi
          </UiButton>
        </div>

        <div v-if="isLoading" class="mt-8" aria-label="Memuat laporan penjualan" aria-busy="true">
          <div class="grid items-start gap-4 md:grid-cols-[minmax(0,1.4fr)_minmax(16rem,0.6fr)]">
            <div class="h-44 animate-pulse rounded-xl border border-border bg-card" />
            <div class="h-40 animate-pulse rounded-xl bg-secondary" />
          </div>
          <div class="mt-4 h-[28rem] animate-pulse rounded-xl border border-border bg-card" />
        </div>

        <template v-else-if="analytics">
          <div class="mt-8 grid items-start gap-4 md:grid-cols-[minmax(0,1.4fr)_minmax(16rem,0.6fr)]">
            <article class="rounded-xl border border-border bg-card p-5 sm:p-6">
              <div class="flex items-center gap-2 text-sm font-medium text-muted-foreground">
                <PhTrendUp :size="18" aria-hidden="true" />
                Total pendapatan lunas
              </div>
              <p class="mt-4 break-words text-3xl font-semibold tracking-[-0.04em] sm:text-4xl">
                {{ formatCurrency(analytics.total_revenue) }}
              </p>
              <p class="mt-2 text-sm text-muted-foreground">Akumulasi seluruh transaksi berstatus paid.</p>
            </article>

            <article class="rounded-xl border border-accent-foreground/15 bg-accent p-5 sm:p-6">
              <div class="flex items-center gap-2 text-sm font-medium text-accent-foreground">
                <PhReceipt :size="18" aria-hidden="true" />
                Transaksi lunas
              </div>
              <p class="mt-4 text-4xl font-semibold tracking-[-0.04em] tabular-nums sm:text-5xl">
                {{ formatNumber(analytics.total_transactions) }}
              </p>
              <p class="mt-2 text-sm text-accent-foreground/80">Pembayaran yang sudah berhasil dikonfirmasi.</p>
            </article>
          </div>

          <section class="mt-4 overflow-hidden rounded-xl border border-border bg-card" aria-labelledby="revenue-trend-title">
            <div class="flex flex-col gap-3 border-b border-border px-5 py-5 sm:flex-row sm:items-end sm:justify-between sm:px-7">
              <div>
                <div class="flex items-center gap-2">
                  <PhChartLineUp :size="19" class="text-accent-foreground" aria-hidden="true" />
                  <h2 id="revenue-trend-title" class="text-xl font-semibold tracking-[-0.03em]">Tren pendapatan 7 hari</h2>
                </div>
                <p class="mt-1 text-sm text-muted-foreground">Enam hari sebelumnya hingga hari ini, berdasarkan transaksi lunas.</p>
              </div>
              <div class="sm:text-right">
                <p class="text-xs text-muted-foreground">Total 7 hari</p>
                <p class="mt-0.5 font-semibold tabular-nums">{{ formatCurrency(sevenDayRevenue) }}</p>
              </div>
            </div>

            <div class="grid xl:grid-cols-[minmax(0,1fr)_19rem]">
              <div class="min-w-0 px-3 pb-5 pt-4 sm:px-6">
                <ClientOnly>
                  <AdminRevenueTrendChart :points="analytics.revenue_last_7_days" />
                  <template #fallback>
                    <div class="h-64 animate-pulse rounded-lg bg-secondary/60 sm:h-72 lg:h-80" />
                  </template>
                </ClientOnly>
                <p v-if="!hasRevenueTrend" class="mt-1 text-center text-xs text-muted-foreground">
                  Belum ada pendapatan lunas dalam tujuh hari terakhir.
                </p>
              </div>

              <div class="border-t border-border xl:border-l xl:border-t-0">
                <div
                  v-for="period in periodRows"
                  :key="period.label"
                  class="grid grid-cols-[1fr_auto] items-center gap-5 border-b border-border px-5 py-4 last:border-b-0 sm:px-7 xl:px-5 xl:py-5"
                >
                  <div>
                    <p class="text-sm font-medium">{{ period.label }}</p>
                    <p class="mt-0.5 text-xs text-muted-foreground">
                      {{ formatNumber(period.value.transactions) }} transaksi
                    </p>
                  </div>
                  <p class="text-right text-sm font-semibold tabular-nums">
                    {{ formatCurrency(period.value.revenue) }}
                  </p>
                </div>
              </div>
            </div>
          </section>

          <section class="mt-4 overflow-hidden rounded-xl border border-border bg-card" aria-labelledby="top-products-title">
            <div class="flex flex-col gap-2 border-b border-border px-5 py-5 sm:flex-row sm:items-end sm:justify-between sm:px-7">
              <div>
                <h2 id="top-products-title" class="text-xl font-semibold tracking-[-0.03em]">5 produk terlaris</h2>
                <p class="mt-1 text-sm text-muted-foreground">Diurutkan berdasarkan total item pada transaksi lunas.</p>
              </div>
              <p class="text-xs text-muted-foreground">Maksimal 5 produk</p>
            </div>

            <div v-if="analytics.top_selling_products.length === 0" class="px-5 py-14 text-center sm:px-7">
              <PhCoffee :size="28" class="mx-auto text-muted-foreground" aria-hidden="true" />
              <p class="mt-3 font-medium">Belum ada data penjualan</p>
              <p class="mt-1 text-sm text-muted-foreground">Produk akan muncul setelah transaksi pertama berstatus lunas.</p>
            </div>

            <template v-else>
              <div class="hidden sm:block">
                <table class="w-full border-collapse text-left">
                  <thead>
                    <tr class="border-b border-border bg-secondary/40 text-xs font-medium text-muted-foreground">
                      <th class="w-16 px-7 py-3 font-medium">Peringkat</th>
                      <th class="px-4 py-3 font-medium">Produk</th>
                      <th class="px-4 py-3 text-right font-medium">Terjual</th>
                      <th class="px-7 py-3 text-right font-medium">Pendapatan</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="(product, index) in analytics.top_selling_products"
                      :key="product.product_id ?? `${product.product_name}-${index}`"
                      class="border-b border-border last:border-b-0"
                    >
                      <td class="px-7 py-4">
                        <span class="grid size-7 place-items-center rounded-md bg-secondary text-xs font-semibold tabular-nums">
                          {{ index + 1 }}
                        </span>
                      </td>
                      <td class="px-4 py-4 font-medium">{{ product.product_name }}</td>
                      <td class="px-4 py-4 text-right text-sm tabular-nums">
                        {{ formatNumber(product.quantity_sold) }} item
                      </td>
                      <td class="px-7 py-4 text-right text-sm font-semibold tabular-nums">
                        {{ formatCurrency(product.revenue) }}
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>

              <ol class="divide-y divide-border sm:hidden">
                <li
                  v-for="(product, index) in analytics.top_selling_products"
                  :key="product.product_id ?? `${product.product_name}-${index}`"
                  class="grid grid-cols-[2rem_1fr] gap-3 px-5 py-4"
                >
                  <span class="grid size-7 place-items-center rounded-md bg-secondary text-xs font-semibold tabular-nums">
                    {{ index + 1 }}
                  </span>
                  <div class="min-w-0">
                    <p class="truncate font-medium">{{ product.product_name }}</p>
                    <div class="mt-1 flex flex-wrap items-center justify-between gap-2 text-sm">
                      <span class="text-muted-foreground">{{ formatNumber(product.quantity_sold) }} item</span>
                      <span class="font-semibold tabular-nums">{{ formatCurrency(product.revenue) }}</span>
                    </div>
                  </div>
                </li>
              </ol>
            </template>
          </section>

          <nav class="mt-4 grid gap-3 sm:grid-cols-3" aria-label="Akses cepat dashboard">
            <NuxtLink
              to="/admin/products"
              class="flex items-center justify-between rounded-xl border border-border bg-card px-5 py-4 text-sm font-semibold transition-colors hover:bg-secondary/45 focus-visible:ring-[3px] focus-visible:ring-ring/20"
            >
              <span class="flex items-center gap-2"><PhPackage :size="18" /> Kelola produk</span>
              <span aria-hidden="true">→</span>
            </NuxtLink>
            <NuxtLink
              to="/admin/transactions"
              class="flex items-center justify-between rounded-xl border border-border bg-card px-5 py-4 text-sm font-semibold transition-colors hover:bg-secondary/45 focus-visible:ring-[3px] focus-visible:ring-ring/20"
            >
              <span class="flex items-center gap-2"><PhReceipt :size="18" /> Riwayat transaksi</span>
              <span aria-hidden="true">→</span>
            </NuxtLink>
            <NuxtLink
              to="/admin/users"
              class="flex items-center justify-between rounded-xl border border-border bg-card px-5 py-4 text-sm font-semibold transition-colors hover:bg-secondary/45 focus-visible:ring-[3px] focus-visible:ring-ring/20"
            >
              <span class="flex items-center gap-2"><PhUsersThree :size="18" /> Kelola kasir</span>
              <span aria-hidden="true">→</span>
            </NuxtLink>
          </nav>
        </template>
      </section>
    </div>
  </main>
</template>
