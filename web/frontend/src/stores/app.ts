import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAppStore = defineStore('app', () => {
  const backendOnline = ref(false)

  async function checkHealth() {
    try {
      const res = await fetch('/health')
      backendOnline.value = res.ok
    } catch {
      backendOnline.value = false
    }
  }

  return { backendOnline, checkHealth }
})
