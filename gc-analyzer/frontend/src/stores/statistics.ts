import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { statisticsApi, diagnosisApi } from '@/api/statistics'
import type { GCModel, GCDiagnosis } from '@/types'

export const useStatisticsStore = defineStore('statistics', () => {
  // State
  const models = ref<Map<string, GCModel>>(new Map())
  const diagnoses = ref<Map<string, GCDiagnosis>>(new Map())
  const loading = ref(false)
  const calculating = ref(false)
  const error = ref<string | null>(null)

  // Current file
  const currentFileId = ref<string | null>(null)

  // Getters
  const currentModel = computed(() =>
    currentFileId.value ? models.value.get(currentFileId.value) : null
  )

  const currentDiagnosis = computed(() =>
    currentFileId.value ? diagnoses.value.get(currentFileId.value) : null
  )

  const healthScore = computed(() =>
    currentDiagnosis.value?.healthScore ?? 100
  )

  const issues = computed(() =>
    currentDiagnosis.value?.issues ?? []
  )

  const criticalIssues = computed(() =>
    issues.value.filter(i => i.severity === 'critical')
  )

  const warningIssues = computed(() =>
    issues.value.filter(i => i.severity === 'warning')
  )

  const mostSeriousProblem = computed(() =>
    currentDiagnosis.value?.mostSeriousProblem
  )

  const throughput = computed(() =>
    currentModel.value?.throughput ?? 0
  )

  const pauseStats = computed(() =>
    currentModel.value?.pauseStats
  )

  const memoryStats = computed(() =>
    currentModel.value?.memoryStats
  )

  const objectStats = computed(() =>
    currentModel.value?.objectStats
  )

  const phaseStats = computed(() =>
    currentModel.value?.phaseStats
  )

  const timeRange = computed(() =>
    currentModel.value?.timeRange
  )

  // Actions
  const fetchStatistics = async (fileId: string) => {
    loading.value = true
    error.value = null

    try {
      const model = await statisticsApi.get(fileId)
      models.value.set(fileId, model)
      currentFileId.value = fileId
      return model
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch statistics'
      throw e
    } finally {
      loading.value = false
    }
  }

  const calculateStatistics = async (fileId: string) => {
    calculating.value = true
    error.value = null

    try {
      const model = await statisticsApi.calculate(fileId)
      models.value.set(fileId, model)
      currentFileId.value = fileId
      return model
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to calculate statistics'
      throw e
    } finally {
      calculating.value = false
    }
  }

  const fetchDiagnosis = async (fileId: string) => {
    loading.value = true
    error.value = null

    try {
      const diagnosis = await diagnosisApi.get(fileId)
      diagnoses.value.set(fileId, diagnosis)
      return diagnosis
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to fetch diagnosis'
      throw e
    } finally {
      loading.value = false
    }
  }

  const refreshDiagnosis = async (fileId: string) => {
    calculating.value = true
    error.value = null

    try {
      const diagnosis = await diagnosisApi.refresh(fileId)
      diagnoses.value.set(fileId, diagnosis)
      return diagnosis
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to refresh diagnosis'
      throw e
    } finally {
      calculating.value = false
    }
  }

  const updateModel = (fileId: string, model: GCModel) => {
    models.value.set(fileId, model)
  }

  const updateDiagnosis = (fileId: string, diagnosis: GCDiagnosis) => {
    diagnoses.value.set(fileId, diagnosis)
  }

  const setCurrentFile = (fileId: string | null) => {
    currentFileId.value = fileId
  }

  const getModel = (fileId: string) => models.value.get(fileId)

  const getDiagnosis = (fileId: string) => diagnoses.value.get(fileId)

  const reset = () => {
    models.value.clear()
    diagnoses.value.clear()
    currentFileId.value = null
    loading.value = false
    calculating.value = false
    error.value = null
  }

  return {
    // State
    models,
    diagnoses,
    loading,
    calculating,
    error,
    currentFileId,

    // Getters
    currentModel,
    currentDiagnosis,
    healthScore,
    issues,
    criticalIssues,
    warningIssues,
    mostSeriousProblem,
    throughput,
    pauseStats,
    memoryStats,
    objectStats,
    phaseStats,
    timeRange,

    // Actions
    fetchStatistics,
    calculateStatistics,
    fetchDiagnosis,
    refreshDiagnosis,
    updateModel,
    updateDiagnosis,
    setCurrentFile,
    getModel,
    getDiagnosis,
    reset,
  }
})
