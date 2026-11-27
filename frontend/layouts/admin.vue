<script setup lang="ts">
import {
  Coffee,
  LayoutDashboard,
  ReceiptText,
  Package,
  Users,
  ArrowUpRight,
  ChevronDown,
  LogOut,
  Menu,
  X,
} from "lucide-vue-next";

const route = useRoute();
const auth = useAuthStore();

const isMobileOpen = ref(false);
const isProfileOpen = ref(false);
const profileMenuRef = ref<HTMLElement | null>(null);

const roleLabels: Record<string, string> = {
  admin: "Admin",
  owner: "Owner",
  cashier: "Kasir",
};

const userName = computed(() => auth.user?.name || "Admin KopiCok");
const userRole = computed(() => roleLabels[auth.user?.role ?? ""] ?? "Owner");
const userInitials = computed(
  () =>
    userName.value
      .split(/\s+/)
      .slice(0, 2)
      .map((part) => part.charAt(0))
      .join("")
      .toLocaleUpperCase("id-ID") || "AD",
);

const menuItems = [
  {
    label: "Ringkasan",
    title: "Ringkasan Penjualan",
    to: "/dashboard",
    icon: LayoutDashboard,
  },
  {
    label: "Transaksi",
    title: "Riwayat Transaksi",
    to: "/admin/transactions",
    icon: ReceiptText,
  },
  {
    label: "Produk",
    title: "Manajemen Produk",
    to: "/admin/products",
    icon: Package,
  },
  {
    label: "Akun Kasir",
    title: "Manajemen Akun Kasir",
    to: "/admin/users",
    icon: Users,
  },
];

const currentPageTitle = computed(() => {
  const matched = menuItems.find((item) =>
    item.to === "/dashboard"
      ? route.path === "/dashboard"
      : route.path.startsWith(item.to),
  );
  return matched ? matched.title : "Dashboard Admin";
});

const isActive = (path: string) => {
  if (path === "/dashboard") return route.path === "/dashboard";
  return route.path.startsWith(path);
};

async function handleLogout(): Promise<void> {
  isProfileOpen.value = false;
  isMobileOpen.value = false;
  await auth.logout();
}

const handleClickOutside = (event: MouseEvent) => {
  if (
    profileMenuRef.value &&
    !profileMenuRef.value.contains(event.target as Node)
  ) {
    isProfileOpen.value = false;
  }
};

onMounted(() => {
  document.addEventListener("click", handleClickOutside);
});

onUnmounted(() => {
  document.removeEventListener("click", handleClickOutside);
});
</script>

<template>
  <div class="min-h-screen bg-white text-[#232B20] flex antialiased">
    <aside
      class="hidden lg:flex lg:w-60 lg:flex-col lg:fixed lg:inset-y-0 bg-[#232B20] text-[#E2D6C6]"
    >
      <div
        class="h-16 px-6 flex items-center gap-3 border-b border-[#E2D6C6]/15"
      >
        <div
          class="w-8 h-8 rounded-lg bg-[#E2D6C6] text-[#232B20] flex items-center justify-center shrink-0"
        >
          <Coffee class="w-4 h-4" />
        </div>
        <div class="leading-tight">
          <p class="font-bold text-base tracking-tight text-[#E2D6C6]">
            KopiCok
          </p>
          <p class="text-[11px] text-[#E2D6C6]/65">Admin Panel</p>
        </div>
      </div>

      <nav class="flex-1 px-3 py-5 space-y-1 overflow-y-auto text-sm">
        <NuxtLink
          v-for="item in menuItems"
          :key="item.to"
          :to="item.to"
          :class="[
            isActive(item.to)
              ? 'bg-[#E2D6C6] text-[#232B20] font-semibold'
              : 'text-[#E2D6C6]/75 hover:text-[#E2D6C6] hover:bg-[#E2D6C6]/10',
            'flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors',
          ]"
        >
          <component :is="item.icon" class="w-4 h-4 shrink-0" />
          <span>{{ item.label }}</span>
        </NuxtLink>
      </nav>

      <div class="p-3 border-t border-[#E2D6C6]/15">
        <button
          type="button"
          @click="handleLogout"
          class="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-xs font-medium text-[#E2D6C6]/70 hover:text-red-300 hover:bg-red-500/15 transition-colors"
        >
          <LogOut class="w-4 h-4 shrink-0" />
          <span>Keluar Akun</span>
        </button>
      </div>
    </aside>

    <div
      v-if="isMobileOpen"
      class="fixed inset-0 z-40 bg-[#232B20]/50 lg:hidden"
      @click="isMobileOpen = false"
    />

    <aside
      :class="[
        isMobileOpen ? 'translate-x-0' : '-translate-x-full',
        'fixed inset-y-0 left-0 z-50 w-60 bg-[#232B20] text-[#E2D6C6] transition-transform duration-200 flex flex-col lg:hidden',
      ]"
    >
      <div
        class="h-16 px-5 flex items-center justify-between border-b border-[#E2D6C6]/15"
      >
        <div class="flex items-center gap-2.5">
          <div
            class="w-8 h-8 rounded-lg bg-[#E2D6C6] text-[#232B20] flex items-center justify-center"
          >
            <Coffee class="w-4 h-4" />
          </div>
          <span class="font-bold text-base text-[#E2D6C6]">KopiCok</span>
        </div>
        <button
          type="button"
          @click="isMobileOpen = false"
          class="p-1.5 text-[#E2D6C6]/70 hover:text-[#E2D6C6]"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <nav class="flex-1 p-3 space-y-1 text-sm">
        <NuxtLink
          v-for="item in menuItems"
          :key="item.to"
          :to="item.to"
          @click="isMobileOpen = false"
          :class="[
            isActive(item.to)
              ? 'bg-[#E2D6C6] text-[#232B20] font-semibold'
              : 'text-[#E2D6C6]/75 hover:text-[#E2D6C6] hover:bg-[#E2D6C6]/10',
            'flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors',
          ]"
        >
          <component :is="item.icon" class="w-4 h-4 shrink-0" />
          <span>{{ item.label }}</span>
        </NuxtLink>
      </nav>

      <div class="p-3 border-t border-[#E2D6C6]/15">
        <button
          type="button"
          @click="handleLogout"
          class="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-xs font-medium text-[#E2D6C6]/70 hover:text-red-300 hover:bg-red-500/15"
        >
          <LogOut class="w-4 h-4 shrink-0" />
          <span>Keluar Akun</span>
        </button>
      </div>
    </aside>

    <div class="flex-1 lg:pl-60 flex flex-col min-w-0 bg-white">
      <header
        class="h-16 bg-white border-b border-[#232B20]/15 px-5 lg:px-8 flex items-center justify-between gap-4 sticky top-0 z-30"
      >
        <div class="flex items-center gap-3">
          <button
            type="button"
            @click="isMobileOpen = true"
            class="lg:hidden p-2 -ml-2 rounded-lg text-[#232B20] hover:bg-[#E2D6C6]/40"
          >
            <Menu class="w-5 h-5" />
          </button>
          <h2 class="text-sm font-semibold text-[#232B20]">
            {{ currentPageTitle }}
          </h2>
        </div>

        <div class="flex items-center gap-3">
          <NuxtLink
            to="/pos"
            target="_blank"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[#232B20] text-[#E2D6C6] hover:bg-[#232B20]/90 text-xs font-medium transition-colors"
          >
            <span>Buka Kasir</span>
            <ArrowUpRight class="w-3.5 h-3.5" />
          </NuxtLink>

          <div class="h-5 w-px bg-[#232B20]/15" />

          <div ref="profileMenuRef" class="relative">
            <button
              type="button"
              @click="isProfileOpen = !isProfileOpen"
              class="flex items-center gap-2.5 py-1.5 px-2 rounded-lg hover:bg-[#E2D6C6]/35 transition-colors"
            >
              <div
                class="w-8 h-8 rounded-full bg-[#232B20] text-[#E2D6C6] font-semibold text-xs flex items-center justify-center"
              >
                {{ userInitials }}
              </div>
              <div class="hidden sm:block text-left leading-tight">
                <p class="text-xs font-semibold text-[#232B20]">
                  {{ userName }}
                </p>
                <p class="text-[11px] text-[#232B20]/60">{{ userRole }}</p>
              </div>
              <ChevronDown class="w-3.5 h-3.5 text-[#232B20]/65" />
            </button>

            <div
              v-if="isProfileOpen"
              class="absolute right-0 mt-2 w-44 bg-[#232B20] text-[#E2D6C6] border border-[#E2D6C6]/15 rounded-xl shadow-md py-1.5 z-50"
            >
              <button
                type="button"
                @click="handleLogout"
                class="w-full flex items-center gap-2.5 px-3.5 py-2 text-xs font-medium text-red-300 hover:bg-red-500/15 transition-colors"
              >
                <LogOut class="w-3.5 h-3.5" />
                <span>Keluar Akun</span>
              </button>
            </div>
          </div>
        </div>
      </header>

      <main class="flex-1 p-5 lg:p-8 max-w-[1400px] w-full mx-auto">
        <slot />
      </main>
    </div>
  </div>
</template>
