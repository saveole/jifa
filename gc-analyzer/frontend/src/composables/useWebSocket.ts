import { ref, onUnmounted, computed } from 'vue'
import type {
  WebSocketMessage,
  MessageType,
  SubscribePayload,
  ProgressPayload
} from '@/types'
import { GCEvent, GCModel, GCDiagnosis } from '@/types'

export type ConnectionStatus = 'connecting' | 'connected' | 'disconnected' | 'reconnecting'

export interface WebSocketOptions {
  url?: string
  reconnectAttempts?: number
  reconnectInterval?: number
  heartbeatInterval?: number
  onEvent?: (event: GCEvent) => void
  onStats?: (stats: GCModel) => void
  onDiagnosis?: (diagnosis: GCDiagnosis) => void
  onProgress?: (progress: ProgressPayload) => void
  onError?: (error: string) => void
}

export function useWebSocket(options: WebSocketOptions = {}) {
  const {
    url = import.meta.env.VITE_WS_URL || `${location.protocol === 'https:' ? 'wss:' : 'ws:'}//${location.host}/ws`,
    reconnectAttempts = 5,
    reconnectInterval = 3000,
    heartbeatInterval = 30000,
    onEvent,
    onStats,
    onDiagnosis,
    onProgress,
    onError,
  } = options

  let ws: WebSocket | null = null
  let reconnectCount = 0
  let heartbeatTimer: ReturnType<typeof setInterval> | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null

  const status = ref<ConnectionStatus>('disconnected')
  const clientId = ref<string>('')
  const lastError = ref<string>('')

  const isConnected = computed(() => status.value === 'connected')

  const connect = (): Promise<void> => {
    return new Promise((resolve, reject) => {
      if (ws?.readyState === WebSocket.OPEN) {
        resolve()
        return
      }

      status.value = 'connecting'
      lastError.value = ''

      try {
        ws = new WebSocket(url)

        ws.onopen = () => {
          status.value = 'connected'
          reconnectCount = 0
          startHeartbeat()
          resolve()
        }

        ws.onclose = (event) => {
          status.value = 'disconnected'
          stopHeartbeat()

          if (!event.wasClean && reconnectCount < reconnectAttempts) {
            scheduleReconnect()
          }
        }

        ws.onerror = (error) => {
          lastError.value = 'WebSocket connection error'
          onError?.('WebSocket connection error')
          status.value = 'disconnected'
          reject(error)
        }

        ws.onmessage = (event) => {
          handleMessage(event.data)
        }
      } catch (error) {
        status.value = 'disconnected'
        reject(error)
      }
    })
  }

  const disconnect = () => {
    stopHeartbeat()
    clearReconnectTimer()

    if (ws) {
      ws.close(1000, 'Client disconnect')
      ws = null
    }

    status.value = 'disconnected'
  }

  const scheduleReconnect = () => {
    if (reconnectTimer) return

    status.value = 'reconnecting'
    reconnectCount++

    reconnectTimer = setTimeout(() => {
      reconnectTimer = null
      connect().catch(() => {
        // Reconnect failed, will retry again if under limit
      })
    }, reconnectInterval * reconnectCount) // Exponential backoff
  }

  const clearReconnectTimer = () => {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  const startHeartbeat = () => {
    stopHeartbeat()
    heartbeatTimer = setInterval(() => {
      if (ws?.readyState === WebSocket.OPEN) {
        send('ping', {})
      }
    }, heartbeatInterval)
  }

  const stopHeartbeat = () => {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
  }

  const send = (type: MessageType, payload?: unknown) => {
    if (ws?.readyState !== WebSocket.OPEN) {
      console.warn('WebSocket is not connected')
      return false
    }

    const message: WebSocketMessage = {
      type,
      timestamp: new Date().toISOString(),
      payload: payload ? JSON.parse(JSON.stringify(payload)) : undefined,
    }

    ws.send(JSON.stringify(message))
    return true
  }

  const handleMessage = (data: string) => {
    try {
      const message: WebSocketMessage = JSON.parse(data)
      const { type, payload } = message

      switch (type) {
        case 'connected':
          if (payload && typeof payload === 'object' && 'client_id' in payload) {
            clientId.value = (payload as { client_id: string }).client_id
          }
          break

        case 'event':
          if (payload && typeof payload === 'object') {
            onEvent?.(payload as GCEvent)
          }
          break

        case 'stats':
          if (payload && typeof payload === 'object') {
            onStats?.(payload as GCModel)
          }
          break

        case 'diagnosis':
          if (payload && typeof payload === 'object') {
            onDiagnosis?.(payload as GCDiagnosis)
          }
          break

        case 'progress':
          if (payload && typeof payload === 'object') {
            onProgress?.(payload as ProgressPayload)
          }
          break

        case 'error':
          if (payload && typeof payload === 'object') {
            const errorPayload = payload as { message?: string }
            lastError.value = errorPayload.message || 'Unknown error'
            onError?.(lastError.value)
          }
          break

        case 'pong':
          // Heartbeat response, no action needed
          break
      }
    } catch (error) {
      console.error('Failed to parse WebSocket message:', error)
    }
  }

  const subscribe = (fileId: string, topics: string[] = ['events', 'stats', 'progress']) => {
    const payload: SubscribePayload = { fileId, topics }
    return send('subscribe', payload)
  }

  const unsubscribe = (fileId: string) => {
    return send('unsubscribe', { fileId })
  }

  const getProgress = (fileId: string) => {
    return send('get_progress', { fileId })
  }

  const cancelParse = (fileId: string) => {
    return send('cancel_parse', { fileId })
  }

  // Cleanup on unmount
  onUnmounted(() => {
    disconnect()
  })

  return {
    // State
    status,
    clientId,
    lastError,
    isConnected,

    // Methods
    connect,
    disconnect,
    send,
    subscribe,
    unsubscribe,
    getProgress,
    cancelParse,
  }
}
