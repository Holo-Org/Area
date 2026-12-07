<script lang="ts">
  let { name, link }: { name: string; link: string } = $props()
</script>

<section>
  <p class="text">{name}</p>
  <p class="attr" title={name}>hover me</p>
  <a class="url" href={link}>open</a>
  <div class="html">{@html name}</div>
</section>
