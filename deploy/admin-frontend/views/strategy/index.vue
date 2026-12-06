<template>
  <div class="strategy-wrap">
    <iframe class="strategy-frame" :src="src" frameborder="0" allow="clipboard-write"></iframe>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { getToken } from '@/utils/auth'

const src = computed(() => {
  const t = getToken() || ''
  return `/_admin/strategy.html?embed=1&token=${encodeURIComponent(t)}`
})
</script>

<style scoped>
.strategy-wrap {
  width: 100%;
  height: calc(100vh - 120px);
  background: #fff;
  border-radius: 4px;
  overflow: hidden;
}
.strategy-frame {
  width: 100%;
  height: 100%;
  display: block;
}
</style>
