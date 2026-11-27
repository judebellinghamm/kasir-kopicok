<script setup lang="ts">
import {
  PhArrowLeft,
  PhCheckCircle,
  PhCircleNotch,
  PhCoffee,
  PhMagnifyingGlass,
  PhPackage,
  PhPencilSimple,
  PhPlus,
  PhSignOut,
  PhTrash,
  PhWarningCircle,
} from "@phosphor-icons/vue";
import ProductDeleteDialog from "~/components/admin/ProductDeleteDialog.vue";
import ProductFormDialog from "~/components/admin/ProductFormDialog.vue";
import ProductImage from "~/components/ProductImage.vue";
import type { Category, Product, ProductInput } from "~/types/api";

definePageMeta({
  layout: "admin",
  middleware: ["auth", "owner"],
});

const auth = useAuthStore();
const api = useApi();
const products = ref<Product[]>([]);
const categories = ref<Category[]>([]);
const isLoading = ref(true);
const loadError = ref("");
const searchQuery = ref("");
const notice = ref("");

const formOpen = ref(false);
const formProduct = ref<Product | null>(null);
const formSubmitting = ref(false);
const formError = ref("");
const categorySubmitting = ref(false);
const categoryError = ref("");
const createdCategory = ref<Category | null>(null);

const deleteOpen = ref(false);
const deleteProduct = ref<Product | null>(null);
const deleteSubmitting = ref(false);
const deleteError = ref("");

const categoryNames = computed(
  () =>
    new Map(categories.value.map((category) => [category.id, category.name])),
);
const sortedCategories = computed(() =>
  [...categories.value].sort((a, b) => a.name.localeCompare(b.name, "id")),
);
const filteredProducts = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase("id");
  return [...products.value]
    .filter((product) => {
      if (!query) return true;
      const categoryName = categoryNames.value.get(product.category_id) ?? "";
      return (
        product.name.toLocaleLowerCase("id").includes(query) ||
        categoryName.toLocaleLowerCase("id").includes(query)
      );
    })
    .sort((a, b) => a.name.localeCompare(b.name, "id"));
});
const availableCount = computed(
  () =>
    products.value.filter(
      (product) =>
        product.availability_status === "available" && product.stock > 0,
    ).length,
);

useSeoMeta({
  title: "Manajemen Produk | KopiCok",
  description: "Kelola produk, harga, stok, dan status menu KopiCok.",
});

onMounted(loadMenu);

function formatCurrency(value: number): string {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format(value);
}

function categoryName(product: Product): string {
  return (
    categoryNames.value.get(product.category_id) ?? "Kategori tidak ditemukan"
  );
}

function showCreateDialog(): void {
  notice.value = "";
  formError.value = "";
  categoryError.value = "";
  createdCategory.value = null;
  formProduct.value = null;
  formOpen.value = true;
}

function showEditDialog(product: Product): void {
  notice.value = "";
  formError.value = "";
  categoryError.value = "";
  createdCategory.value = null;
  formProduct.value = product;
  formOpen.value = true;
}

function closeFormDialog(): void {
  if (formSubmitting.value) return;
  formOpen.value = false;
  formError.value = "";
  categoryError.value = "";
  createdCategory.value = null;
}

function showDeleteDialog(product: Product): void {
  notice.value = "";
  deleteError.value = "";
  deleteProduct.value = product;
  deleteOpen.value = true;
}

function closeDeleteDialog(): void {
  if (deleteSubmitting.value) return;
  deleteOpen.value = false;
  deleteProduct.value = null;
  deleteError.value = "";
}

async function loadMenu(): Promise<void> {
  isLoading.value = true;
  loadError.value = "";
  try {
    const [productData, categoryData] = await Promise.all([
      api.request<Product[]>("/admin/products"),
      api.request<Category[]>("/categories"),
    ]);
    products.value = productData;
    categories.value = categoryData;
  } catch (error) {
    loadError.value =
      error instanceof Error
        ? error.message
        : "Daftar produk tidak dapat dimuat. Coba lagi.";
  } finally {
    isLoading.value = false;
  }
}

async function saveProduct(
  input: ProductInput,
  image: File | null,
): Promise<void> {
  formSubmitting.value = true;
  formError.value = "";
  const editedID = formProduct.value?.id;
  const formData = new FormData();
  formData.append("category_id", String(input.category_id));
  formData.append("name", input.name);
  formData.append("price", String(input.price));
  formData.append("stock", String(input.stock));
  formData.append("availability_status", input.availability_status);
  if (image) {
    formData.append("image", image, image.name);
  }

  try {
    const savedProduct = await api.request<Product>(
      editedID ? `/admin/products/${editedID}` : "/admin/products",
      {
        method: editedID ? "PUT" : "POST",
        body: formData,
      },
    );

    if (editedID) {
      products.value = products.value.map((product) =>
        product.id === editedID ? savedProduct : product,
      );
      notice.value = `${savedProduct.name} berhasil diperbarui.`;
    } else {
      products.value = [...products.value, savedProduct];
      notice.value = `${savedProduct.name} berhasil ditambahkan.`;
    }

    formOpen.value = false;
    formProduct.value = null;
  } catch (error) {
    formError.value =
      error instanceof Error
        ? error.message
        : "Produk tidak dapat disimpan. Coba lagi.";
  } finally {
    formSubmitting.value = false;
  }
}

async function createCategory(name: string): Promise<void> {
  if (categorySubmitting.value) return;
  categorySubmitting.value = true;
  categoryError.value = "";
  createdCategory.value = null;

  try {
    const category = await api.request<Category>("/admin/categories", {
      method: "POST",
      body: { name },
    });
    categories.value = [...categories.value, category];
    createdCategory.value = category;
  } catch (error) {
    categoryError.value =
      error instanceof Error
        ? error.message
        : "Kategori tidak dapat ditambahkan. Coba lagi.";
  } finally {
    categorySubmitting.value = false;
  }
}

async function confirmDelete(): Promise<void> {
  if (!deleteProduct.value) return;
  deleteSubmitting.value = true;
  deleteError.value = "";
  const product = deleteProduct.value;

  try {
    await api.request<void>(`/admin/products/${product.id}`, {
      method: "DELETE",
    });
    products.value = products.value.filter((item) => item.id !== product.id);
    notice.value = `${product.name} berhasil dihapus.`;
    deleteOpen.value = false;
    deleteProduct.value = null;
  } catch (error) {
    deleteError.value =
      error instanceof Error
        ? error.message
        : "Produk tidak dapat dihapus. Coba lagi.";
  } finally {
    deleteSubmitting.value = false;
  }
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
              Manajemen produk
            </h1>
            <p
              class="mt-3 text-sm leading-6 text-muted-foreground sm:text-base"
            >
              Atur nama, harga, stok, dan ketersediaan menu yang dilihat kasir.
            </p>
          </div>
          <UiButton :disabled="isLoading" @click="showCreateDialog">
            <PhPlus :size="18" weight="bold" />
            Tambah produk
          </UiButton>
        </div>

        <div class="mt-7 grid gap-3 sm:grid-cols-2">
          <div class="rounded-xl border border-border bg-card p-5">
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm text-muted-foreground">Total produk</p>
                <p class="mt-2 text-3xl font-semibold tracking-[-0.04em]">
                  {{ products.length }}
                </p>
              </div>
              <span
                class="grid size-9 place-items-center rounded-lg bg-secondary text-secondary-foreground"
              >
                <PhPackage :size="19" />
              </span>
            </div>
          </div>
          <div class="rounded-xl border border-border bg-card p-5">
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm text-muted-foreground">Tersedia di kasir</p>
                <p class="mt-2 text-3xl font-semibold tracking-[-0.04em]">
                  {{ availableCount }}
                </p>
              </div>
              <span
                class="grid size-9 place-items-center rounded-lg bg-accent text-accent-foreground"
              >
                <PhCheckCircle :size="19" />
              </span>
            </div>
          </div>
        </div>

        <div
          v-if="notice"
          role="status"
          aria-live="polite"
          class="mt-5 flex items-start gap-2.5 rounded-lg border border-accent-foreground/15 bg-accent px-4 py-3 text-sm text-accent-foreground"
        >
          <PhCheckCircle :size="18" class="mt-0.5 shrink-0" />
          <span>{{ notice }}</span>
        </div>

        <div
          class="mt-7 overflow-hidden rounded-xl border border-border bg-card"
        >
          <div
            class="flex flex-col gap-3 border-b border-border p-4 sm:flex-row sm:items-center sm:justify-between"
          >
            <div class="relative w-full sm:max-w-sm">
              <PhMagnifyingGlass
                :size="18"
                class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-muted-foreground"
              />
              <UiInput
                v-model="searchQuery"
                type="search"
                aria-label="Cari produk"
                placeholder="Cari produk atau kategori"
                class="pl-10"
              />
            </div>
            <p class="text-xs text-muted-foreground">
              {{ filteredProducts.length }} dari {{ products.length }} produk
            </p>
          </div>

          <div
            v-if="isLoading"
            class="grid min-h-64 place-items-center px-5 py-12 text-center"
          >
            <div>
              <PhCircleNotch
                :size="25"
                class="mx-auto animate-spin text-muted-foreground"
              />
              <p class="mt-3 text-sm text-muted-foreground">
                Memuat katalog...
              </p>
            </div>
          </div>

          <div
            v-else-if="loadError"
            class="grid min-h-64 place-items-center px-5 py-12 text-center"
          >
            <div class="max-w-sm">
              <PhWarningCircle :size="28" class="mx-auto text-destructive" />
              <h2 class="mt-3 font-semibold">Katalog belum dapat dimuat</h2>
              <p class="mt-1 text-sm leading-6 text-muted-foreground">
                {{ loadError }}
              </p>
              <UiButton class="mt-5" variant="outline" @click="loadMenu"
                >Coba lagi</UiButton
              >
            </div>
          </div>

          <div
            v-else-if="filteredProducts.length === 0"
            class="grid min-h-64 place-items-center px-5 py-12 text-center"
          >
            <div class="max-w-sm">
              <PhPackage :size="28" class="mx-auto text-muted-foreground" />
              <h2 class="mt-3 font-semibold">
                {{
                  products.length
                    ? "Produk tidak ditemukan"
                    : "Belum ada produk"
                }}
              </h2>
              <p class="mt-1 text-sm leading-6 text-muted-foreground">
                {{
                  products.length
                    ? "Coba gunakan kata pencarian lain."
                    : "Tambahkan produk pertama agar menu tampil di kasir."
                }}
              </p>
              <UiButton
                v-if="!products.length"
                class="mt-5"
                @click="showCreateDialog"
              >
                <PhPlus :size="17" />
                Tambah produk
              </UiButton>
            </div>
          </div>

          <template v-else>
            <div class="hidden overflow-x-auto sm:block">
              <table class="w-full min-w-[760px] border-collapse text-left">
                <thead>
                  <tr
                    class="border-b border-border bg-secondary/45 text-xs font-medium text-muted-foreground"
                  >
                    <th class="px-5 py-3">Produk</th>
                    <th class="px-5 py-3">Kategori</th>
                    <th class="px-5 py-3">Harga</th>
                    <th class="px-5 py-3">Stok</th>
                    <th class="px-5 py-3">Status</th>
                    <th class="px-5 py-3 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="product in filteredProducts"
                    :key="product.id"
                    class="border-b border-border last:border-0 hover:bg-secondary/25"
                  >
                    <td class="px-5 py-4">
                      <div class="flex min-w-0 items-center gap-3">
                        <ProductImage
                          :src="product.image_url"
                          :alt="`Gambar ${product.name}`"
                          class="size-11 shrink-0 rounded-lg border border-border"
                        />
                        <div class="min-w-0">
                          <p class="truncate font-medium">{{ product.name }}</p>
                          <p class="mt-0.5 text-xs text-muted-foreground">
                            ID {{ product.id }}
                          </p>
                        </div>
                      </div>
                    </td>
                    <td class="px-5 py-4 text-sm text-muted-foreground">
                      {{ categoryName(product) }}
                    </td>
                    <td class="px-5 py-4 text-sm font-semibold tabular-nums">
                      {{ formatCurrency(product.price) }}
                    </td>
                    <td class="px-5 py-4 text-sm tabular-nums">
                      {{ product.stock }}
                    </td>
                    <td class="px-5 py-4">
                      <span
                        class="inline-flex rounded-full px-2.5 py-1 text-xs font-medium"
                        :class="
                          product.availability_status === 'available' &&
                          product.stock > 0
                            ? 'bg-accent text-accent-foreground'
                            : 'bg-destructive/10 text-destructive'
                        "
                      >
                        {{
                          product.availability_status === "available" &&
                          product.stock > 0
                            ? "Tersedia"
                            : "Habis"
                        }}
                      </span>
                    </td>
                    <td class="px-5 py-4">
                      <div class="flex justify-end gap-1">
                        <UiButton
                          variant="ghost"
                          size="icon-sm"
                          :aria-label="`Edit ${product.name}`"
                          @click="showEditDialog(product)"
                        >
                          <PhPencilSimple :size="17" />
                        </UiButton>
                        <UiButton
                          variant="ghost"
                          size="icon-sm"
                          class="text-destructive hover:bg-destructive/10"
                          :aria-label="`Hapus ${product.name}`"
                          @click="showDeleteDialog(product)"
                        >
                          <PhTrash :size="17" />
                        </UiButton>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div class="divide-y divide-border sm:hidden">
              <article
                v-for="product in filteredProducts"
                :key="product.id"
                class="p-4"
              >
                <div class="flex items-start justify-between gap-4">
                  <div class="flex min-w-0 items-center gap-3">
                    <ProductImage
                      :src="product.image_url"
                      :alt="`Gambar ${product.name}`"
                      class="size-12 shrink-0 rounded-lg border border-border"
                    />
                    <div class="min-w-0">
                      <p class="truncate font-semibold">{{ product.name }}</p>
                      <p class="mt-1 text-xs text-muted-foreground">
                        {{ categoryName(product) }}
                      </p>
                    </div>
                  </div>
                  <span
                    class="shrink-0 rounded-full px-2.5 py-1 text-xs font-medium"
                    :class="
                      product.availability_status === 'available' &&
                      product.stock > 0
                        ? 'bg-accent text-accent-foreground'
                        : 'bg-destructive/10 text-destructive'
                    "
                  >
                    {{
                      product.availability_status === "available" &&
                      product.stock > 0
                        ? "Tersedia"
                        : "Habis"
                    }}
                  </span>
                </div>
                <div class="mt-4 flex items-end justify-between gap-4">
                  <div>
                    <p class="font-semibold tabular-nums">
                      {{ formatCurrency(product.price) }}
                    </p>
                    <p class="mt-0.5 text-xs text-muted-foreground">
                      Stok {{ product.stock }}
                    </p>
                  </div>
                  <div class="flex gap-1">
                    <UiButton
                      variant="outline"
                      size="icon-sm"
                      :aria-label="`Edit ${product.name}`"
                      @click="showEditDialog(product)"
                    >
                      <PhPencilSimple :size="17" />
                    </UiButton>
                    <UiButton
                      variant="outline"
                      size="icon-sm"
                      class="text-destructive"
                      :aria-label="`Hapus ${product.name}`"
                      @click="showDeleteDialog(product)"
                    >
                      <PhTrash :size="17" />
                    </UiButton>
                  </div>
                </div>
              </article>
            </div>
          </template>
        </div>
      </section>
    </div>

    <ProductFormDialog
      :open="formOpen"
      :product="formProduct"
      :categories="sortedCategories"
      :submitting="formSubmitting"
      :server-error="formError"
      :category-submitting="categorySubmitting"
      :category-error="categoryError"
      :created-category="createdCategory"
      @close="closeFormDialog"
      @submit="saveProduct"
      @create-category="createCategory"
    />
    <ProductDeleteDialog
      :open="deleteOpen"
      :product="deleteProduct"
      :submitting="deleteSubmitting"
      :server-error="deleteError"
      @close="closeDeleteDialog"
      @confirm="confirmDelete"
    />
  </main>
</template>
