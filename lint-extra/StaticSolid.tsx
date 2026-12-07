export default function StaticSolid() {
  return (
    <div>
      <a href="javascript:window.__pwned=3">static attribute</a>
      <a href={'javascript:window.__pwned=4'}>string literal in an expression</a>
    </div>
  )
}
