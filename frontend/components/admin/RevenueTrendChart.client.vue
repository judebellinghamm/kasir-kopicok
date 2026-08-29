<script setup lang="ts">
import {
  CategoryScale,
  Chart as ChartJS,
  Filler,
  Legend,
  LinearScale,
  LineElement,
  PointElement,
  Tooltip,
  type ChartData,
  type ChartOptions,
} from 'chart.js'
import { Line } from 'vue-chartjs'
import type { DailyRevenue } from '~/types/api'

const props = defineProps<{
  points: DailyRevenue[]
}>()

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend, Filler)

const currencyFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})
const compactCurrencyFormatter = new Intl.NumberFormat('id-ID', {
  notation: 'compact',
  maximumFractionDigits: 1,
})
const shortDateFormatter = new Intl.DateTimeFormat('id-ID', {
  weekday: 'short',
  day: 'numeric',
  month: 'short',
  timeZone: 'Asia/Jakarta',
})
const longDateFormatter = new Intl.DateTimeFormat('id-ID', {
  day: 'numeric',
  month: 'long',
  year: 'numeric',
  timeZone: 'Asia/Jakarta',
})

const chartData = ref<ChartData<'line'>>({ labels: [], datasets: [] })
watch(
  () => props.points,
  (points) => {
    chartData.value = {
      labels: points.map(point => shortDateFormatter.format(parseAnalyticsDate(point.date))),
      datasets: [{
        label: 'Pendapatan',
        data: points.map(point => point.revenue),
        borderColor: '#346538',
        backgroundColor: '#346538',
        pointBackgroundColor: '#f7f6f3',
        pointBorderColor: '#346538',
        pointBorderWidth: 2,
        pointRadius: 3,
        pointHoverRadius: 5,
        borderWidth: 2,
        tension: 0.32,
        fill: false,
      }],
    }
  },
  { immediate: true, deep: true },
)

const chartOptions: ChartOptions<'line'> = {
  responsive: true,
  maintainAspectRatio: false,
  animation: window.matchMedia('(prefers-reduced-motion: reduce)').matches
    ? false
    : { duration: 240 },
  interaction: {
    mode: 'index',
    intersect: false,
  },
  plugins: {
    legend: { display: false },
    tooltip: {
      displayColors: false,
      backgroundColor: '#111111',
      titleColor: '#ffffff',
      bodyColor: '#ffffff',
      padding: 12,
      callbacks: {
        label: context => `Pendapatan: ${formatCurrency(context.parsed.y ?? 0)}`,
      },
    },
  },
  scales: {
    x: {
      border: { display: false },
      grid: { display: false },
      ticks: {
        color: '#686662',
        font: { family: 'Geist Variable', size: 11 },
        maxRotation: 0,
      },
    },
    y: {
      beginAtZero: true,
      border: { display: false },
      grid: { color: '#e0dfdc' },
      ticks: {
        color: '#686662',
        font: { family: 'Geist Variable', size: 11 },
        maxTicksLimit: 5,
        callback: value => `Rp${compactCurrencyFormatter.format(Number(value))}`,
      },
    },
  },
}

const accessibleLabel = computed(() => {
  const values = props.points
    .map(point => `${formatLongDate(point.date)} ${formatCurrency(point.revenue)}`)
    .join(', ')
  return `Grafik tren pendapatan tujuh hari terakhir. ${values}.`
})

function parseAnalyticsDate(value: string): Date {
  return new Date(`${value}T00:00:00+07:00`)
}

function formatLongDate(value: string): string {
  return longDateFormatter.format(parseAnalyticsDate(value))
}

function formatCurrency(value: number): string {
  return currencyFormatter.format(value)
}
</script>

<template>
  <div class="h-64 w-full sm:h-72 lg:h-80">
    <Line
      :data="chartData"
      :options="chartOptions"
      role="img"
      :aria-label="accessibleLabel"
      aria-describedby="revenue-trend-data"
    >
      Grafik tren pendapatan tidak dapat ditampilkan oleh browser ini.
    </Line>

    <table id="revenue-trend-data" class="sr-only">
      <caption>Data pendapatan tujuh hari terakhir</caption>
      <thead>
        <tr>
          <th scope="col">Tanggal</th>
          <th scope="col">Pendapatan</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="point in points" :key="point.date">
          <td>{{ formatLongDate(point.date) }}</td>
          <td>{{ formatCurrency(point.revenue) }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
