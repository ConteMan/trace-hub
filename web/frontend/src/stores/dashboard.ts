import { defineStore } from 'pinia'
import { ref } from 'vue'
import { dashboardApi } from '@/api/dashboard'
import type { DashboardSummary, DomainCount } from '@/types/api'

export const useDashboardStore = defineStore('dashboard', () => {
  const summary = ref<DashboardSummary | null>(null)
  const domains = ref<DomainCount[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function fetchSummary() {
    loading.value = true
    error.value = null
    try {
      summary.value = await dashboardApi.summary()
    } catch (e: any) {
      error.value = e.message
    } finally {
      loading.value = false
    }
  }

  async function fetchDomains() {
    try {
      domains.value = await dashboardApi.domains(20)
    } catch {
      // non-critical
    }
  }

  return { summary, domains, loading, error, fetchSummary, fetchDomains }
})
