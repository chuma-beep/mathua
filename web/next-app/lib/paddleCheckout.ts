// Paddle.js is the only way to turn a created transaction into a payment form.
// The server creates the transaction and returns Paddle's checkout URL, which
// points back at this page with `_ptxn=<id>`; this module loads the script once
// and opens the overlay for that transaction.

type PaddleCheckoutOptions = {
  transactionId?: string
  items?: Array<{ priceId: string; quantity: number }>
  customer?: { email?: string }
  settings?: Record<string, unknown>
}

type PaddleEvent = {
  name?: string
  type?: string
  data?: unknown
  detail?: unknown
}

type PaddleInstance = {
  Environment?: { set(environment: string): void }
  Initialize(options: Record<string, unknown>): void
  Checkout: { open(options: PaddleCheckoutOptions): void }
}

declare global {
  interface Window {
    Paddle?: PaddleInstance
  }
}

export function paddleClientToken(): string {
  return process.env.NEXT_PUBLIC_PADDLE_CLIENT_TOKEN ?? ''
}

export function paddleEnvironment(): 'sandbox' | 'production' {
  return process.env.NEXT_PUBLIC_PADDLE_ENVIRONMENT === 'production' ? 'production' : 'sandbox'
}

let loading: Promise<PaddleInstance | null> | null = null
let initialized = false
let completionHandler: (() => void) | null = null

function initialize(paddle: PaddleInstance, token: string) {
  if (initialized) return
  initialized = true
  // Production is Paddle.js's built-in default; only set the environment
  // explicitly when targeting sandbox.
  if (paddleEnvironment() === 'sandbox') {
    paddle.Environment?.set('sandbox')
  }
  paddle.Initialize({
    token,
    eventCallback: (event: PaddleEvent) => {
      if (event?.name === 'checkout.completed') {
        completionHandler?.()
      }
    },
  })
}

export function loadPaddle(token = paddleClientToken()): Promise<PaddleInstance | null> {
  if (typeof window === 'undefined' || !token) return Promise.resolve(null)
  if (window.Paddle) {
    initialize(window.Paddle, token)
    return Promise.resolve(window.Paddle)
  }
  if (!loading) {
    loading = new Promise<PaddleInstance | null>((resolve, reject) => {
      const script = document.createElement('script')
      script.src = 'https://cdn.paddle.com/paddle/v2/paddle.js'
      script.async = true
      script.onload = () => {
        if (window.Paddle) {
          initialize(window.Paddle, token)
          resolve(window.Paddle)
        } else {
          reject(new Error('Paddle.js loaded without a Paddle object'))
        }
      }
      script.onerror = () => reject(new Error('Paddle.js did not load'))
      document.head.appendChild(script)
    }).catch(() => {
      loading = null
      return null
    })
  }
  return loading
}

// openPaddleCheckout shows the overlay for a transaction the server already
// created. The price and amount come from that transaction, never from this
// page, so a client cannot change what is charged.
export async function openPaddleCheckout(options: {
  transactionId: string
  successUrl: string
  onCompleted?: () => void
}): Promise<boolean> {
  const paddle = await loadPaddle()
  if (!paddle) return false
  completionHandler = options.onCompleted ?? null
  paddle.Checkout.open({
    transactionId: options.transactionId,
    settings: { successUrl: options.successUrl },
  })
  return true
}
