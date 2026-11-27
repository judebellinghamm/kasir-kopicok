<script setup lang="ts">
import {
  PhArrowLeft,
  PhCheckCircle,
  PhCircleNotch,
  PhCoffee,
  PhMagnifyingGlass,
  PhPencilSimple,
  PhPlus,
  PhProhibit,
  PhSignOut,
  PhTrash,
  PhUserCircle,
  PhUsersThree,
  PhWarningCircle,
} from "@phosphor-icons/vue";
import UserDeleteDialog from "~/components/admin/UserDeleteDialog.vue";
import UserFormDialog from "~/components/admin/UserFormDialog.vue";
import type { CashierInput, ManagedCashier } from "~/types/api";

definePageMeta({
  layout: "admin",
  middleware: ["auth", "owner"],
});

const auth = useAuthStore();
const api = useApi();
const users = ref<ManagedCashier[]>([]);
const isLoading = ref(true);
const loadError = ref("");
const searchQuery = ref("");
const notice = ref("");

const formOpen = ref(false);
const formUser = ref<ManagedCashier | null>(null);
const formSubmitting = ref(false);
const formError = ref("");

const deleteOpen = ref(false);
const deleteUser = ref<ManagedCashier | null>(null);
const deleteSubmitting = ref(false);
const deleteError = ref("");

const privilegedRoleLabel = computed(() =>
  auth.user?.role === "admin" ? "Admin" : "Owner",
);
const activeCount = computed(
  () => users.value.filter((user) => user.status === "active").length,
);
const inactiveCount = computed(() => users.value.length - activeCount.value);
const filteredUsers = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase("id");
  return [...users.value]
    .filter((user) => {
      if (!query) return true;
      return (
        user.name.toLocaleLowerCase("id").includes(query) ||
        effectiveUsername(user).toLocaleLowerCase("id").includes(query)
      );
    })
    .sort((a, b) => {
      if (a.status !== b.status) return a.status === "active" ? -1 : 1;
      return a.name.localeCompare(b.name, "id");
    });
});

useSeoMeta({
  title: "Manajemen Akun Kasir | KopiCok",
  description: "Tambah, ubah, dan nonaktifkan akun kasir KopiCok.",
});

onMounted(loadUsers);

function effectiveUsername(user: ManagedCashier): string {
  return user.username || user.login_identifier || "-";
}

function formatDate(value: string): string {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "-";
  return new Intl.DateTimeFormat("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    timeZone: "Asia/Jakarta",
  }).format(date);
}

function showCreateDialog(): void {
  notice.value = "";
  formError.value = "";
  formUser.value = null;
  formOpen.value = true;
}

function showEditDialog(user: ManagedCashier): void {
  notice.value = "";
  formError.value = "";
  formUser.value = user;
  formOpen.value = true;
}

function closeFormDialog(): void {
  if (formSubmitting.value) return;
  formOpen.value = false;
  formError.value = "";
}

function showDeleteDialog(user: ManagedCashier): void {
  if (user.status === "inactive") return;
  notice.value = "";
  deleteError.value = "";
  deleteUser.value = user;
  deleteOpen.value = true;
}

function closeDeleteDialog(): void {
  if (deleteSubmitting.value) return;
  deleteOpen.value = false;
  deleteUser.value = null;
  deleteError.value = "";
}

async function loadUsers(): Promise<void> {
  isLoading.value = true;
  loadError.value = "";
  try {
    users.value = await api.request<ManagedCashier[]>("/admin/users");
  } catch (error) {
    loadError.value =
      error instanceof Error
        ? error.message
        : "Daftar akun kasir tidak dapat dimuat. Coba lagi.";
  } finally {
    isLoading.value = false;
  }
}

async function saveUser(input: CashierInput): Promise<void> {
  formSubmitting.value = true;
  formError.value = "";
  const editedID = formUser.value?.id;

  try {
    const savedUser = await api.request<ManagedCashier>(
      editedID ? `/admin/users/${editedID}` : "/admin/users",
      {
        method: editedID ? "PUT" : "POST",
        body: {
          name: input.name,
          login_identifier: input.login_identifier,
          password: input.password ?? "",
          status: input.status,
        },
      },
    );

    if (editedID) {
      users.value = users.value.map((user) =>
        user.id === editedID ? savedUser : user,
      );
      notice.value = `${savedUser.name} berhasil diperbarui.`;
    } else {
      users.value = [...users.value, savedUser];
      notice.value = `${savedUser.name} berhasil ditambahkan sebagai kasir.`;
    }
    formOpen.value = false;
    formUser.value = null;
  } catch (error) {
    formError.value =
      error instanceof Error
        ? error.message
        : "Akun kasir tidak dapat disimpan. Coba lagi.";
  } finally {
    formSubmitting.value = false;
  }
}

async function confirmDelete(): Promise<void> {
  if (!deleteUser.value) return;
  deleteSubmitting.value = true;
  deleteError.value = "";
  const user = deleteUser.value;

  try {
    await api.request<void>(`/admin/users/${user.id}`, { method: "DELETE" });
    const updatedAt = new Date().toISOString();
    users.value = users.value.map((item) =>
      item.id === user.id
        ? { ...item, status: "inactive", updated_at: updatedAt }
        : item,
    );
    notice.value = `${user.name} dinonaktifkan. Riwayat akun tetap tersimpan.`;
    deleteOpen.value = false;
    deleteUser.value = null;
  } catch (error) {
    deleteError.value =
      error instanceof Error
        ? error.message
        : "Akses kasir tidak dapat dihapus. Coba lagi.";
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
              Manajemen akun kasir
            </h1>
            <p
              class="mt-3 text-sm leading-6 text-muted-foreground sm:text-base"
            >
              Kelola kredensial dan akses masuk tim kasir tanpa menghapus
              riwayat transaksi mereka.
            </p>
          </div>
          <UiButton :disabled="isLoading" @click="showCreateDialog">
            <PhPlus :size="18" weight="bold" />
            Tambah kasir
          </UiButton>
        </div>

        <div class="mt-7 grid gap-3 sm:grid-cols-3">
          <article class="rounded-xl border border-border bg-card p-5">
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm text-muted-foreground">Total akun</p>
                <p
                  class="mt-2 text-3xl font-semibold tracking-[-0.04em] tabular-nums"
                >
                  {{ users.length }}
                </p>
              </div>
              <span
                class="grid size-9 place-items-center rounded-lg bg-secondary text-secondary-foreground"
              >
                <PhUsersThree :size="19" />
              </span>
            </div>
          </article>
          <article
            class="rounded-xl border border-accent-foreground/15 bg-accent p-5"
          >
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm text-accent-foreground/80">Aktif</p>
                <p
                  class="mt-2 text-3xl font-semibold tracking-[-0.04em] tabular-nums"
                >
                  {{ activeCount }}
                </p>
              </div>
              <span
                class="grid size-9 place-items-center rounded-lg bg-card/70 text-accent-foreground"
              >
                <PhCheckCircle :size="19" />
              </span>
            </div>
          </article>
          <article class="rounded-xl border border-border bg-card p-5">
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm text-muted-foreground">Nonaktif</p>
                <p
                  class="mt-2 text-3xl font-semibold tracking-[-0.04em] tabular-nums"
                >
                  {{ inactiveCount }}
                </p>
              </div>
              <span
                class="grid size-9 place-items-center rounded-lg bg-destructive/10 text-destructive"
              >
                <PhProhibit :size="19" />
              </span>
            </div>
          </article>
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

        <section
          class="mt-7 overflow-hidden rounded-xl border border-border bg-card"
          aria-labelledby="cashier-table-title"
        >
          <div
            class="flex flex-col gap-3 border-b border-border p-4 sm:flex-row sm:items-end sm:justify-between sm:px-5 sm:py-5"
          >
            <div>
              <h2
                id="cashier-table-title"
                class="text-xl font-semibold tracking-[-0.03em]"
              >
                Daftar kasir
              </h2>
              <p class="mt-1 text-sm text-muted-foreground">
                Akun nonaktif tetap ditampilkan untuk kebutuhan audit.
              </p>
            </div>
            <div class="w-full sm:max-w-sm">
              <div class="relative">
                <PhMagnifyingGlass
                  :size="18"
                  class="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-muted-foreground"
                />
                <UiInput
                  v-model="searchQuery"
                  type="search"
                  aria-label="Cari akun kasir"
                  placeholder="Cari nama atau username"
                  class="pl-10"
                />
              </div>
              <p
                v-if="!isLoading"
                class="mt-1.5 text-right text-xs text-muted-foreground"
                aria-live="polite"
              >
                {{ filteredUsers.length }} dari {{ users.length }} akun
              </p>
            </div>
          </div>

          <div
            v-if="isLoading"
            class="grid min-h-64 place-items-center px-5 py-12 text-center"
            aria-busy="true"
          >
            <div>
              <PhCircleNotch
                :size="25"
                class="mx-auto animate-spin text-muted-foreground"
              />
              <p class="mt-3 text-sm text-muted-foreground">
                Memuat akun kasir...
              </p>
            </div>
          </div>

          <div
            v-else-if="loadError"
            class="grid min-h-64 place-items-center px-5 py-12 text-center"
          >
            <div class="max-w-sm">
              <PhWarningCircle :size="28" class="mx-auto text-destructive" />
              <h2 class="mt-3 font-semibold">Akun kasir belum dapat dimuat</h2>
              <p class="mt-1 text-sm leading-6 text-muted-foreground">
                {{ loadError }}
              </p>
              <UiButton class="mt-5" variant="outline" @click="loadUsers"
                >Coba lagi</UiButton
              >
            </div>
          </div>

          <div
            v-else-if="filteredUsers.length === 0"
            class="grid min-h-64 place-items-center px-5 py-12 text-center"
          >
            <div class="max-w-sm">
              <PhUserCircle :size="30" class="mx-auto text-muted-foreground" />
              <h2 class="mt-3 font-semibold">
                {{
                  users.length ? "Akun tidak ditemukan" : "Belum ada akun kasir"
                }}
              </h2>
              <p class="mt-1 text-sm leading-6 text-muted-foreground">
                {{
                  users.length
                    ? "Coba gunakan kata pencarian lain."
                    : "Tambahkan akun pertama agar tim dapat masuk ke halaman kasir."
                }}
              </p>
              <UiButton
                v-if="!users.length"
                class="mt-5"
                @click="showCreateDialog"
              >
                <PhPlus :size="17" />
                Tambah kasir
              </UiButton>
            </div>
          </div>

          <template v-else>
            <div class="hidden overflow-x-auto md:block">
              <table class="w-full min-w-[780px] border-collapse text-left">
                <caption class="sr-only">
                  Daftar akun kasir KopiCok
                </caption>
                <thead>
                  <tr
                    class="border-b border-border bg-secondary/40 text-xs text-muted-foreground"
                  >
                    <th class="px-6 py-3 font-medium">Kasir</th>
                    <th class="px-4 py-3 font-medium">Username</th>
                    <th class="px-4 py-3 font-medium">Status</th>
                    <th class="px-4 py-3 font-medium">Dibuat</th>
                    <th class="px-6 py-3 text-right font-medium">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="user in filteredUsers"
                    :key="user.id"
                    class="border-b border-border last:border-b-0 hover:bg-secondary/25"
                  >
                    <td class="px-6 py-4">
                      <div class="flex min-w-0 items-center gap-3">
                        <span
                          class="grid size-10 shrink-0 place-items-center rounded-lg bg-secondary text-secondary-foreground"
                        >
                          <PhUserCircle :size="22" />
                        </span>
                        <div class="min-w-0">
                          <p class="truncate font-medium">{{ user.name }}</p>
                          <p class="mt-0.5 text-xs text-muted-foreground">
                            ID {{ user.id }}
                          </p>
                        </div>
                      </div>
                    </td>
                    <td class="px-4 py-4 font-mono text-sm">
                      {{ effectiveUsername(user) }}
                    </td>
                    <td class="px-4 py-4">
                      <span
                        class="inline-flex rounded-full px-2.5 py-1 text-xs font-semibold"
                        :class="
                          user.status === 'active'
                            ? 'bg-accent text-accent-foreground'
                            : 'bg-destructive/10 text-destructive'
                        "
                      >
                        {{ user.status === "active" ? "Aktif" : "Nonaktif" }}
                      </span>
                    </td>
                    <td class="px-4 py-4 text-sm text-muted-foreground">
                      {{ formatDate(user.created_at) }}
                    </td>
                    <td class="px-6 py-4">
                      <div class="flex justify-end gap-1">
                        <UiButton
                          variant="ghost"
                          size="icon-sm"
                          :aria-label="`Edit ${user.name}`"
                          @click="showEditDialog(user)"
                        >
                          <PhPencilSimple :size="17" />
                        </UiButton>
                        <UiButton
                          variant="ghost"
                          size="icon-sm"
                          class="text-destructive hover:bg-destructive/10"
                          :disabled="user.status === 'inactive'"
                          :aria-label="
                            user.status === 'inactive'
                              ? `${user.name} sudah nonaktif`
                              : `Hapus akses ${user.name}`
                          "
                          @click="showDeleteDialog(user)"
                        >
                          <PhTrash :size="17" />
                        </UiButton>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div class="divide-y divide-border md:hidden">
              <article v-for="user in filteredUsers" :key="user.id" class="p-5">
                <div class="flex items-start justify-between gap-4">
                  <div class="flex min-w-0 items-center gap-3">
                    <span
                      class="grid size-11 shrink-0 place-items-center rounded-lg bg-secondary text-secondary-foreground"
                    >
                      <PhUserCircle :size="23" />
                    </span>
                    <div class="min-w-0">
                      <p class="truncate font-semibold">{{ user.name }}</p>
                      <p
                        class="mt-1 truncate font-mono text-xs text-muted-foreground"
                      >
                        {{ effectiveUsername(user) }}
                      </p>
                    </div>
                  </div>
                  <span
                    class="shrink-0 rounded-full px-2.5 py-1 text-xs font-semibold"
                    :class="
                      user.status === 'active'
                        ? 'bg-accent text-accent-foreground'
                        : 'bg-destructive/10 text-destructive'
                    "
                  >
                    {{ user.status === "active" ? "Aktif" : "Nonaktif" }}
                  </span>
                </div>
                <div
                  class="mt-5 flex items-end justify-between gap-4 border-t border-border pt-4"
                >
                  <div>
                    <p class="text-xs text-muted-foreground">Dibuat</p>
                    <p class="mt-1 text-sm font-medium">
                      {{ formatDate(user.created_at) }}
                    </p>
                  </div>
                  <div class="flex gap-1">
                    <UiButton
                      variant="outline"
                      size="icon-sm"
                      :aria-label="`Edit ${user.name}`"
                      @click="showEditDialog(user)"
                    >
                      <PhPencilSimple :size="17" />
                    </UiButton>
                    <UiButton
                      variant="outline"
                      size="icon-sm"
                      class="text-destructive"
                      :disabled="user.status === 'inactive'"
                      :aria-label="
                        user.status === 'inactive'
                          ? `${user.name} sudah nonaktif`
                          : `Hapus akses ${user.name}`
                      "
                      @click="showDeleteDialog(user)"
                    >
                      <PhTrash :size="17" />
                    </UiButton>
                  </div>
                </div>
              </article>
            </div>
          </template>
        </section>
      </section>
    </div>

    <UserFormDialog
      :open="formOpen"
      :user="formUser"
      :submitting="formSubmitting"
      :server-error="formError"
      @close="closeFormDialog"
      @submit="saveUser"
    />
    <UserDeleteDialog
      :open="deleteOpen"
      :user="deleteUser"
      :submitting="deleteSubmitting"
      :server-error="deleteError"
      @close="closeDeleteDialog"
      @confirm="confirmDelete"
    />
  </main>
</template>
