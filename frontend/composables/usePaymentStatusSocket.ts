import type { PaymentStatus, PaymentStatusEvent } from '~/types/api'

export type PaymentSocketState = 'idle' | 'connecting' | 'connected' | 'reconnecting' | 'closed' | 'error'

const terminalPaymentStatuses = new Set<PaymentStatus>([
  'paid',
  'failed',
  'expired',
  'cancelled',
  'refunded',
])

export function usePaymentStatusSocket() {
  const auth = useAuthStore()
  const runtimeConfig = useRuntimeConfig()
  const state = ref<PaymentSocketState>('idle')
  const errorMessage = ref('')
  const reconnectAttempt = ref(0)
  let socket: WebSocket | null = null
  let reconnectTimer: number | null = null
  let watchedOrderID = ''
  let eventListener: ((event: PaymentStatusEvent) => void) | null = null
  let generation = 0
  let shouldReconnect = false

  function connect(orderID: string, listener: (event: PaymentStatusEvent) => void): void {
    disconnect()
    watchedOrderID = orderID.trim()
    eventListener = listener
    reconnectAttempt.value = 0
    errorMessage.value = ''
    shouldReconnect = true
    generation += 1
    openSocket(generation)
  }

  function retry(): void {
    if (!watchedOrderID || !eventListener) return
    clearReconnectTimer()
    socket?.close(1000, 'manual reconnect')
    socket = null
    reconnectAttempt.value = 0
    errorMessage.value = ''
    shouldReconnect = true
    generation += 1
    openSocket(generation)
  }

  function disconnect(): void {
    shouldReconnect = false
    generation += 1
    clearReconnectTimer()
    if (socket && socket.readyState < WebSocket.CLOSING) {
      socket.close(1000, 'payment watch closed')
    }
    socket = null
    watchedOrderID = ''
    eventListener = null
    reconnectAttempt.value = 0
    errorMessage.value = ''
    state.value = 'idle'
  }

  function openSocket(activeGeneration: number): void {
    if (!import.meta.client || activeGeneration !== generation || !shouldReconnect) return
    const token = auth.token
    if (!token) {
      fail('Sesi kasir berakhir. Silakan login kembali untuk memantau pembayaran.')
      return
    }

    state.value = reconnectAttempt.value === 0 ? 'connecting' : 'reconnecting'
    try {
      const candidate = new WebSocket(
        paymentSocketURL(String(runtimeConfig.public.websocketBaseUrl || ''), watchedOrderID),
        ['kopicok-auth', token],
      )
      socket = candidate
      candidate.onopen = () => {
        if (activeGeneration !== generation) {
          candidate.close(1000, 'stale payment watch')
          return
        }
        reconnectAttempt.value = 0
        errorMessage.value = ''
        state.value = 'connected'
      }
      candidate.onmessage = (message) => {
        const event = parsePaymentEvent(message.data, watchedOrderID)
        if (!event || activeGeneration !== generation) return
        eventListener?.(event)
        if (terminalPaymentStatuses.has(event.payment_status)) {
          shouldReconnect = false
          state.value = 'closed'
          candidate.close(1000, 'terminal payment status received')
        }
      }
      candidate.onerror = () => {
        errorMessage.value = 'Koneksi status pembayaran terputus.'
      }
      candidate.onclose = () => {
        if (socket === candidate) socket = null
        if (activeGeneration === generation && shouldReconnect) {
          scheduleReconnect(activeGeneration)
        }
      }
    }
    catch {
      scheduleReconnect(activeGeneration)
    }
  }

  function scheduleReconnect(activeGeneration: number): void {
    if (activeGeneration !== generation || !shouldReconnect) return
    if (reconnectAttempt.value >= 4) {
      fail('Status otomatis belum dapat tersambung. Gunakan tombol sambungkan lagi.')
      return
    }
    reconnectAttempt.value += 1
    state.value = 'reconnecting'
    const delay = Math.min(1000 * 2 ** (reconnectAttempt.value - 1), 8000)
    clearReconnectTimer()
    reconnectTimer = window.setTimeout(() => openSocket(activeGeneration), delay)
  }

  function fail(message: string): void {
    shouldReconnect = false
    state.value = 'error'
    errorMessage.value = message
  }

  function clearReconnectTimer(): void {
    if (reconnectTimer !== null && import.meta.client) {
      window.clearTimeout(reconnectTimer)
    }
    reconnectTimer = null
  }

  onBeforeUnmount(disconnect)

  return {
    state: readonly(state),
    errorMessage: readonly(errorMessage),
    reconnectAttempt: readonly(reconnectAttempt),
    connect,
    retry,
    disconnect,
  }
}

function paymentSocketURL(baseURL: string, orderID: string): string {
  const fallback = window.location.origin
  const url = new URL(baseURL || fallback)
  url.protocol = url.protocol === 'https:' || url.protocol === 'wss:' ? 'wss:' : 'ws:'
  url.pathname = `/api/v1/ws/payments/${encodeURIComponent(orderID)}`
  url.search = ''
  url.hash = ''
  return url.href
}

function parsePaymentEvent(raw: unknown, orderID: string): PaymentStatusEvent | null {
  if (typeof raw !== 'string') return null
  try {
    const event = JSON.parse(raw) as Partial<PaymentStatusEvent>
    if (event.type !== 'payment_status' ||
      event.order_id !== orderID ||
      typeof event.transaction_status !== 'string' ||
      !isPaymentStatus(event.payment_status)) {
      return null
    }
    return event as PaymentStatusEvent
  }
  catch {
    return null
  }
}

function isPaymentStatus(value: unknown): value is PaymentStatus {
  return value === 'pending' ||
    value === 'paid' ||
    value === 'failed' ||
    value === 'expired' ||
    value === 'cancelled' ||
    value === 'refunded'
}
