<script lang="ts">
  let { products }: { products: Array<{ name: string; price: string }> } = $props();
</script>

<section>
  <h1>Products</h1>
  {#each products as product}
    <article>
      <h2>{product.name}</h2>
      <p>{product.price}</p>
    </article>
  {/each}
</section>
