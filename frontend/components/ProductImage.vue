<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { PhImageSquare } from '@phosphor-icons/vue'
import { cn } from '~/lib/utils'

const props = defineProps<{
  src?: string
  alt: string
  class?: HTMLAttributes['class']
}>()

const failed = ref(false)

watch(() => props.src, () => {
  failed.value = false
})
</script>

<template>
  <span :class="cn('relative grid overflow-hidden bg-muted text-muted-foreground', props.class)">
    <img
      v-if="src && !failed"
      :src="src"
      :alt="alt"
      loading="lazy"
      decoding="async"
      class="size-full object-cover"
      @error="failed = true"
    >
    <span v-else class="grid size-full place-items-center" aria-hidden="true">
      <PhImageSquare :size="22" />
    </span>
  </span>
</template>
