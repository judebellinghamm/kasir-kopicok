export type UserRole = 'admin' | 'owner' | 'cashier'
export type UserStatus = 'active' | 'inactive'
export type ProductAvailability = 'available' | 'sold_out'
export type OrderType = 'dine_in' | 'takeaway'
export type PaymentMethod = 'cash' | 'qris' | 'transfer'
export type PaymentStatus = 'pending' | 'paid' | 'failed' | 'expired' | 'cancelled' | 'refunded'
export type OrderVariant = 'ice' | 'hot'

export interface AuthUser {
  id: number
  name: string
  username: string
  login_identifier?: string
  role: UserRole
  status: UserStatus
}

export interface ManagedCashier extends AuthUser {
  role: 'cashier'
  created_at: string
  updated_at: string
}

export interface CashierInput {
  name: string
  login_identifier: string
  password?: string
  status: UserStatus
}

export interface LoginResponse {
  token: string
  token_type: 'Bearer'
  expires_at: string
  user: AuthUser
}

export interface Category {
  id: number
  name: string
  created_at: string
  updated_at: string
}

export interface Product {
  id: number
  category_id: number
  name: string
  price: number
  stock: number
  availability_status: ProductAvailability
  image_url?: string
  created_at: string
  updated_at: string
}

export interface ProductInput {
  category_id: number
  name: string
  price: number
  stock: number
  availability_status: ProductAvailability
}

export interface TransactionItem {
  id: number
  transaction_id: number
  product_id?: number
  product_name_snapshot: string
  variant: OrderVariant | 'unspecified'
  quantity: number
  unit_price: number
  subtotal: number
}

export interface TransactionDetail {
  id: number
  idempotency_key: string
  transaction_number: string
  cashier_id?: number
  cashier_name_snapshot: string
  customer_name: string
  order_type: OrderType
  payment_method: PaymentMethod
  payment_status: PaymentStatus
  midtrans_order_id?: string
  snap_token_url?: string
  total_amount: number
  cash_received: number
  change_amount: number
  created_at: string
  items: TransactionItem[]
}

export interface TransactionListItem {
  id: number
  order_id: string
  transaction_time: string
  customer_name: string
  order_type: OrderType
  payment_method: PaymentMethod
  total_amount: number
  payment_status: PaymentStatus
  cashier_name: string
}

export interface TransactionPagination {
  limit: number
  offset: number
  total: number
  has_more: boolean
}

export interface TransactionPage {
  data: TransactionListItem[]
  pagination: TransactionPagination
}

export interface PaymentStatusEvent {
  type: 'payment_status'
  order_id: string
  transaction_status: string
  payment_status: PaymentStatus
}

export interface AnalyticsPeriod {
  revenue: number
  transactions: number
}

export interface AnalyticsPeriods {
  today: AnalyticsPeriod
  this_week: AnalyticsPeriod
  this_month: AnalyticsPeriod
}

export interface TopSellingProduct {
  product_id?: number
  product_name: string
  quantity_sold: number
  revenue: number
}

export interface DailyRevenue {
  date: string
  revenue: number
}

export interface AnalyticsSummary {
  total_revenue: number
  total_transactions: number
  periods: AnalyticsPeriods
  revenue_last_7_days: DailyRevenue[]
  top_selling_products: TopSellingProduct[]
}

export interface ApiErrorBody {
  error: true
  message: string
}
