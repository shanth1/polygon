export type ConnectionStatus = 'connecting' | 'connected' | 'reconnecting'

interface WebSocketClientOptions {
  url: string
  onMessage: (value: unknown) => void
  onStatus: (status: ConnectionStatus) => void
  onMalformedMessage: () => void
}

export interface WebSocketClient {
  close: () => void
}

export function createWebSocketClient(options: WebSocketClientOptions): WebSocketClient {
  let socket: WebSocket | null = null
  let retry = 0
  let closed = false
  let timer: ReturnType<typeof setTimeout> | null = null

  const connect = () => {
    if (closed) {
      return
    }
    options.onStatus(retry === 0 ? 'connecting' : 'reconnecting')
    socket = new WebSocket(options.url)
    socket.onopen = () => {
      retry = 0
      options.onStatus('connected')
    }
    socket.onmessage = (event) => {
      if (typeof event.data !== 'string') {
        options.onMalformedMessage()
        return
      }
      try {
        options.onMessage(JSON.parse(event.data))
      } catch {
        options.onMalformedMessage()
      }
    }
    socket.onerror = () => {
      socket?.close()
    }
    socket.onclose = () => {
      if (closed) {
        return
      }
      options.onStatus('reconnecting')
      const delay = Math.min(500 * 2 ** retry, 5000)
      retry += 1
      timer = setTimeout(connect, delay)
    }
  }

  connect()

  return {
    close: () => {
      closed = true
      if (timer !== null) {
        clearTimeout(timer)
      }
      if (socket) {
        socket.onclose = null
        socket.close()
      }
    },
  }
}
