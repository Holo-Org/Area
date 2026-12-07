<template>
  <div>
    <a href="javascript:window.__pwned=3">static attribute</a>
    <a :href="'javascript:window.__pwned=4'">string literal in a binding</a>
  </div>
</template>
