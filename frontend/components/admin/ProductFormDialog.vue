<script setup lang="ts">
import {
  PhCheckCircle,
  PhCircleNotch,
  PhImageSquare,
  PhPlus,
  PhUploadSimple,
  PhX,
} from '@phosphor-icons/vue'
import type { Category, Product, ProductAvailability, ProductInput } from '~/types/api'

const maxImageBytes = 5 * 1024 * 1024
const acceptedImageTypes = new Set(['image/jpeg', 'image/png', 'image/webp'])

const props = defineProps<{
  open: boolean
  product: Product | null
  categories: Category[]
  submitting: boolean
  serverError: string
  categorySubmitting: boolean
  categoryError: string
  createdCategory: Category | null
}>()

const emit = defineEmits<{
  close: []
  submit: [input: ProductInput, image: File | null]
  createCategory: [name: string]
}>()

const dialog = ref<HTMLElement | null>(null)
const imageInput = ref<HTMLInputElement | null>(null)
const categoryID = ref('')
const name = ref('')
const price = ref('')
const stock = ref('')
const availabilityStatus = ref<ProductAvailability>('available')
const validationError = ref('')
const imageError = ref('')
const selectedImage = ref<File | null>(null)
const selectedImageURL = ref('')
const imagePreviewFailed = ref(false)
const categoryFormOpen = ref(false)
const newCategoryName = ref('')

const title = computed(() => props.product ? 'Edit produk' : 'Tambah produk')
const description = computed(() => props.product
  ? 'Perbarui detail dan gambar menu yang tampil di kasir.'
  : 'Tambahkan menu baru untuk dijual di kasir.')
const previewSource = computed(() => selectedImageURL.value || props.product?.image_url || '')
const imageActionLabel = computed(() => previewSource.value ? 'Ganti gambar' : 'Pilih gambar')

watch(
  [() => props.open, () => props.product],
  async ([open]) => {
    if (import.meta.client) {
      document.body.style.overflow = open ? 'hidden' : ''
    }
    if (!open) {
      clearSelectedImage()
      return
    }

    categoryID.value = props.product ? String(props.product.category_id) : String(props.categories[0]?.id ?? '')
    name.value = props.product?.name ?? ''
    price.value = props.product ? String(props.product.price) : ''
    stock.value = props.product ? String(props.product.stock) : '0'
    availabilityStatus.value = props.product?.availability_status ?? 'available'
    validationError.value = ''
    imageError.value = ''
    imagePreviewFailed.value = false
    categoryFormOpen.value = false
    newCategoryName.value = ''
    clearSelectedImage()

    await nextTick()
    dialog.value?.focus()
  },
)

watch(() => props.createdCategory, (category) => {
  if (!props.open || !category) return
  categoryID.value = String(category.id)
  categoryFormOpen.value = true
  newCategoryName.value = ''
})

watch(stock, (value) => {
  if (value.trim() === '0') {
    availabilityStatus.value = 'sold_out'
  }
})

onMounted(() => window.addEventListener('keydown', handleKeydown))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleKeydown)
  document.body.style.overflow = ''
  revokeSelectedImageURL()
})

function handleKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && props.open && !props.submitting && !props.categorySubmitting) {
    emit('close')
  }
}

function parseInteger(value: string): number | null {
  if (!/^\d+$/.test(value.trim())) return null
  const parsed = Number(value)
  return Number.isSafeInteger(parsed) ? parsed : null
}

function formatFileSize(bytes: number): string {
  return new Intl.NumberFormat('id-ID', { maximumFractionDigits: 1 }).format(bytes / 1024 / 1024) + ' MB'
}

function handleImageSelection(event: Event): void {
  imageError.value = ''
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] ?? null
  if (!file) return

  if (!acceptedImageTypes.has(file.type)) {
    imageError.value = 'Pilih gambar JPEG, PNG, atau WebP.'
    input.value = ''
    return
  }
  if (file.size > maxImageBytes) {
    imageError.value = 'Ukuran gambar maksimal 5 MB.'
    input.value = ''
    return
  }

  revokeSelectedImageURL()
  selectedImage.value = file
  selectedImageURL.value = URL.createObjectURL(file)
  imagePreviewFailed.value = false
}

function revokeSelectedImageURL(): void {
  if (selectedImageURL.value) {
    URL.revokeObjectURL(selectedImageURL.value)
    selectedImageURL.value = ''
  }
}

function clearSelectedImage(): void {
  revokeSelectedImageURL()
  selectedImage.value = null
  imagePreviewFailed.value = false
  imageError.value = ''
  if (imageInput.value) {
    imageInput.value.value = ''
  }
}

function submitCategory(): void {
  const normalizedName = newCategoryName.value.trim()
  if (!normalizedName || normalizedName.length > 50) return
  emit('createCategory', normalizedName)
}

function submitForm(): void {
  validationError.value = ''
  const parsedCategoryID = parseInteger(categoryID.value)
  const parsedPrice = parseInteger(price.value)
  const parsedStock = parseInteger(stock.value)
  const normalizedName = name.value.trim()

  if (!parsedCategoryID || parsedCategoryID <= 0) {
    validationError.value = 'Pilih kategori produk atau tambahkan kategori baru.'
    return
  }
  if (!normalizedName) {
    validationError.value = 'Nama produk wajib diisi.'
    return
  }
  if (normalizedName.length > 100) {
    validationError.value = 'Nama produk maksimal 100 karakter.'
    return
  }
  if (parsedPrice === null || parsedPrice <= 0) {
    validationError.value = 'Harga harus berupa Rupiah bulat lebih dari 0.'
    return
  }
  if (parsedStock === null || parsedStock < 0 || parsedStock > 2_147_483_647) {
    validationError.value = 'Stok harus berupa bilangan bulat antara 0 dan 2.147.483.647.'
    return
  }
  if (selectedImage.value && (!acceptedImageTypes.has(selectedImage.value.type) || selectedImage.value.size > maxImageBytes)) {
    imageError.value = 'Gambar tidak valid. Pilih JPEG, PNG, atau WebP maksimal 5 MB.'
    return
  }

  emit('submit', {
    category_id: parsedCategoryID,
    name: normalizedName,
    price: parsedPrice,
    stock: parsedStock,
    availability_status: parsedStock === 0 ? 'sold_out' : availabilityStatus.value,
  }, selectedImage.value)
}
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-150"
      enter-from-class="opacity-0"
      leave-active-class="transition-opacity duration-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="open"
        class="fixed inset-0 z-50 grid items-end bg-black/35 sm:place-items-center sm:p-5"
        @mousedown.self="!submitting && !categorySubmitting && emit('close')"
      >
        <section
          ref="dialog"
          role="dialog"
          aria-modal="true"
          aria-labelledby="product-form-title"
          aria-describedby="product-form-description"
          tabindex="-1"
          class="max-h-[96dvh] w-full overflow-y-auto rounded-t-xl border border-border bg-card sm:max-w-2xl sm:rounded-xl"
        >
          <header class="flex items-start justify-between border-b border-border px-5 py-5 sm:px-6">
            <div class="min-w-0">
              <h2 id="product-form-title" class="text-xl font-semibold tracking-[-0.03em]">{{ title }}</h2>
              <p id="product-form-description" class="mt-1 text-sm leading-6 text-muted-foreground">{{ description }}</p>
            </div>
            <UiButton
              variant="ghost"
              size="icon-sm"
              aria-label="Tutup form produk"
              :disabled="submitting || categorySubmitting"
              @click="emit('close')"
            >
              <PhX :size="19" />
            </UiButton>
          </header>

          <form class="space-y-6 px-5 py-5 sm:px-6" @submit.prevent="submitForm">
            <div class="grid gap-5 sm:grid-cols-[10rem_minmax(0,1fr)]">
              <div class="min-w-0 space-y-2">
                <span class="text-sm font-medium">Gambar produk</span>
                <div class="relative aspect-square overflow-hidden rounded-xl border border-border bg-muted">
                  <img
                    v-if="previewSource && !imagePreviewFailed"
                    :src="previewSource"
                    :alt="`Preview gambar ${name || product?.name || 'produk'}`"
                    class="size-full object-cover"
                    @error="imagePreviewFailed = true"
                  >
                  <span v-else class="grid size-full place-items-center text-muted-foreground" aria-hidden="true">
                    <PhImageSquare :size="30" />
                  </span>
                </div>
                <label
                  class="inline-flex h-9 w-full items-center justify-center gap-2 rounded-md border border-border bg-card px-3 text-xs font-semibold transition-colors hover:bg-secondary focus-within:ring-[3px] focus-within:ring-ring/20"
                  :class="submitting ? 'pointer-events-none opacity-45' : ''"
                >
                  <input
                    id="product-image"
                    ref="imageInput"
                    type="file"
                    accept="image/jpeg,image/png,image/webp"
                    class="sr-only"
                    :disabled="submitting"
                    aria-describedby="product-image-hint product-image-error"
                    @change="handleImageSelection"
                  >
                  <PhUploadSimple :size="16" />
                  {{ imageActionLabel }}
                </label>
                <button
                  v-if="selectedImage"
                  type="button"
                  class="w-full text-xs font-medium text-muted-foreground underline decoration-border underline-offset-4 hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/20"
                  :disabled="submitting"
                  @click="clearSelectedImage"
                >
                  Batalkan pilihan
                </button>
                <p id="product-image-hint" class="text-xs leading-5 text-muted-foreground">
                  JPEG, PNG, atau WebP · maks. 5 MB
                  <template v-if="selectedImage"> · {{ formatFileSize(selectedImage.size) }}</template>
                </p>
                <p v-if="imageError" id="product-image-error" role="alert" class="text-xs leading-5 text-destructive">{{ imageError }}</p>
              </div>

              <div class="min-w-0 space-y-5">
                <div class="space-y-2">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <label for="product-category" class="text-sm font-medium">Kategori</label>
                    <button
                      type="button"
                      class="inline-flex items-center gap-1.5 text-xs font-semibold text-accent-foreground underline decoration-accent-foreground/30 underline-offset-4 focus-visible:ring-[3px] focus-visible:ring-ring/20"
                      :disabled="submitting || categorySubmitting"
                      @click="categoryFormOpen = !categoryFormOpen"
                    >
                      <PhPlus :size="14" weight="bold" />
                      Kategori baru
                    </button>
                  </div>
                  <select
                    id="product-category"
                    v-model="categoryID"
                    :disabled="submitting || categories.length === 0"
                    class="h-11 w-full rounded-lg border border-input bg-card px-3.5 text-base transition-colors focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/15 disabled:bg-muted disabled:opacity-60 sm:text-sm"
                  >
                    <option value="" disabled>{{ categories.length ? 'Pilih kategori' : 'Belum ada kategori' }}</option>
                    <option v-for="category in categories" :key="category.id" :value="String(category.id)">
                      {{ category.name }}
                    </option>
                  </select>

                  <div v-if="categoryFormOpen" class="space-y-3 rounded-lg bg-secondary/65 p-3.5">
                    <label for="new-category-name" class="text-xs font-semibold">Nama kategori baru</label>
                    <div class="flex flex-col gap-2 sm:flex-row">
                      <UiInput
                        id="new-category-name"
                        v-model="newCategoryName"
                        maxlength="50"
                        placeholder="Contoh: Non-Coffee"
                        :disabled="categorySubmitting"
                        class="text-base sm:text-sm"
                        @keydown.enter.prevent="submitCategory"
                      />
                      <UiButton
                        type="button"
                        size="sm"
                        :disabled="categorySubmitting || !newCategoryName.trim() || newCategoryName.trim().length > 50"
                        @click="submitCategory"
                      >
                        <PhCircleNotch v-if="categorySubmitting" :size="15" class="animate-spin" />
                        {{ categorySubmitting ? 'Menambah...' : 'Tambahkan' }}
                      </UiButton>
                    </div>
                    <p v-if="categoryError" role="alert" class="text-xs leading-5 text-destructive">{{ categoryError }}</p>
                    <p v-else-if="createdCategory" role="status" class="flex items-center gap-1.5 text-xs font-medium text-accent-foreground">
                      <PhCheckCircle :size="15" weight="fill" />
                      {{ createdCategory.name }} ditambahkan dan dipilih.
                    </p>
                  </div>
                </div>

                <div class="space-y-2">
                  <label for="product-name" class="text-sm font-medium">Nama produk</label>
                  <UiInput
                    id="product-name"
                    v-model="name"
                    autocomplete="off"
                    maxlength="100"
                    placeholder="Contoh: Es KopiCok"
                    :disabled="submitting"
                    class="text-base sm:text-sm"
                  />
                </div>
              </div>
            </div>

            <div class="grid gap-4 sm:grid-cols-3">
              <div class="space-y-2">
                <label for="product-price" class="text-sm font-medium">Harga (Rupiah)</label>
                <UiInput
                  id="product-price"
                  v-model="price"
                  inputmode="numeric"
                  pattern="[0-9]*"
                  placeholder="25000"
                  :disabled="submitting"
                  class="text-base sm:text-sm"
                />
                <p class="text-xs leading-5 text-muted-foreground">Angka bulat tanpa titik.</p>
              </div>
              <div class="space-y-2">
                <label for="product-stock" class="text-sm font-medium">Stok</label>
                <UiInput
                  id="product-stock"
                  v-model="stock"
                  inputmode="numeric"
                  pattern="[0-9]*"
                  placeholder="0"
                  :disabled="submitting"
                  class="text-base sm:text-sm"
                />
              </div>
              <div class="space-y-2">
                <label for="product-status" class="text-sm font-medium">Status</label>
                <select
                  id="product-status"
                  v-model="availabilityStatus"
                  :disabled="submitting || stock.trim() === '0'"
                  class="h-11 w-full rounded-lg border border-input bg-card px-3.5 text-base transition-colors focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/15 disabled:bg-muted disabled:opacity-60 sm:text-sm"
                >
                  <option value="available">Tersedia</option>
                  <option value="sold_out">Habis</option>
                </select>
                <p v-if="stock.trim() === '0'" class="text-xs leading-5 text-muted-foreground">Stok nol otomatis Habis.</p>
              </div>
            </div>

            <p
              v-if="validationError || serverError"
              role="alert"
              class="rounded-lg border border-destructive/20 bg-destructive/8 px-3.5 py-3 text-sm leading-6 text-destructive"
            >
              {{ validationError || serverError }}
            </p>

            <div class="flex flex-col-reverse gap-2 border-t border-border pt-5 sm:flex-row sm:justify-end">
              <UiButton variant="outline" :disabled="submitting || categorySubmitting" @click="emit('close')">Batal</UiButton>
              <UiButton type="submit" :disabled="submitting || categorySubmitting || categories.length === 0">
                <PhCircleNotch v-if="submitting" :size="17" class="animate-spin" />
                {{ submitting ? 'Menyimpan...' : product ? 'Simpan perubahan' : 'Tambah produk' }}
              </UiButton>
            </div>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
