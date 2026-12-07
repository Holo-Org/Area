<script setup lang="ts">
defineProps<{ name: string; link: string }>()
</script>

<template>
  <section>
    <p class="text">{{ name }}</p>
    <p class="attr" :title="name">hover me</p>
    <a class="url" :href="link">open</a>
    <div class="html" v-html="name"></div>
  </section>
</template>
