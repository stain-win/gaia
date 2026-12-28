import { secretLength } from '../../../lib/secret-store'

export const dynamic = 'force-dynamic'

export function GET() {
  const loaded = secretLength() !== undefined
  return Response.json({ status: loaded ? 'ok' : 'unavailable' }, { status: loaded ? 200 : 503 })
}
