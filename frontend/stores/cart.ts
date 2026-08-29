import type { OrderType, OrderVariant, Product } from '~/types/api'

export interface CartItem {
  productId: number
  name: string
  variant: OrderVariant
  unitPrice: number
  stock: number
  quantity: number
}

export const useCartStore = defineStore('cart', () => {
  const items = ref<CartItem[]>([])
  const customerName = ref('')
  const orderType = ref<OrderType>('dine_in')

  const itemCount = computed(() => items.value.reduce((sum, item) => sum + item.quantity, 0))
  const total = computed(() => items.value.reduce(
    (sum, item) => sum + item.unitPrice * item.quantity,
    0,
  ))

  function quantityForProduct(productId: number): number {
    return items.value
      .filter(item => item.productId === productId)
      .reduce((sum, item) => sum + item.quantity, 0)
  }

  function add(product: Product, variant: OrderVariant): boolean {
    if (product.stock <= 0 || product.availability_status !== 'available') {
      return false
    }
    if (quantityForProduct(product.id) >= product.stock) {
      return false
    }
    const existing = items.value.find(item => item.productId === product.id && item.variant === variant)
    if (existing) {
      existing.quantity += 1
      existing.stock = product.stock
      return true
    }
    items.value.push({
      productId: product.id,
      name: product.name,
      variant,
      unitPrice: product.price,
      stock: product.stock,
      quantity: 1,
    })
    return true
  }

  function setQuantity(productId: number, variant: OrderVariant, quantity: number): void {
    const item = items.value.find(candidate => candidate.productId === productId && candidate.variant === variant)
    if (!item) return
    if (quantity <= 0) {
      remove(productId, variant)
      return
    }
    const otherVariantQuantity = quantityForProduct(productId) - item.quantity
    item.quantity = Math.min(quantity, Math.max(item.stock - otherVariantQuantity, 0))
  }

  function remove(productId: number, variant: OrderVariant): void {
    items.value = items.value.filter(item => item.productId !== productId || item.variant !== variant)
  }

  function syncProducts(products: Product[]): void {
    const byId = new Map(products.map(product => [product.id, product]))
    const remainingStock = new Map<number, number>()
    const syncedItems: CartItem[] = []
    for (const item of items.value) {
      const product = byId.get(item.productId)
      if (!product || product.stock <= 0 || product.availability_status !== 'available') {
        continue
      }
      const remaining = remainingStock.get(product.id) ?? product.stock
      const quantity = Math.min(item.quantity, remaining)
      if (quantity <= 0) continue
      syncedItems.push({
        ...item,
        name: product.name,
        unitPrice: product.price,
        stock: product.stock,
        quantity,
      })
      remainingStock.set(product.id, remaining - quantity)
    }
    items.value = syncedItems
  }

  function clear(): void {
    items.value = []
    customerName.value = ''
    orderType.value = 'dine_in'
  }

  return {
    items,
    customerName,
    orderType,
    itemCount,
    total,
    quantityForProduct,
    add,
    setQuantity,
    remove,
    syncProducts,
    clear,
  }
})
