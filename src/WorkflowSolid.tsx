export default function WorkflowSolid(props: { name: string; link: string }) {
  return (
    <section>
      <p class="text">{props.name}</p>
      <p class="attr" title={props.name}>hover me</p>
      <a class="url" href={props.link}>open</a>
      <div class="html" innerHTML={props.name}></div>
    </section>
  )
}
