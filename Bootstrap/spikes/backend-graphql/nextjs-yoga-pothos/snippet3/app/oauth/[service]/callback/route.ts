// Plain HTTP route next to /graphql: GET /oauth/:service/callback
export async function GET(request: Request, { params }: { params: Promise<{ service: string }> }) {
  const { service } = await params
  const code = new URL(request.url).searchParams.get('code') ?? ''
  return new Response(`OAuth callback for ${service} (code=${code})`)
}
