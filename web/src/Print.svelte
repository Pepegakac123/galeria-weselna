<script>
  let { photo } = $props()
</script>

<figure>
  <img
    src={photo.url}
    width={photo.width}
    height={photo.height}
    alt={photo.caption || `Zdjęcie od: ${photo.guest}`}
    loading="lazy"
  />
  <figcaption>
    <strong>{photo.guest}</strong>
    {photo.caption}
  </figcaption>
</figure>

<style>
  figure {
    padding: 0.625rem 0.625rem 0;
    background: var(--odbitka);
    box-shadow: 0 10px 22px -12px var(--cien);
  }

  img {
    display: block;
    width: 100%;
    height: auto;
  }

  figcaption {
    padding: 0.5rem 0.125rem 0.75rem;
    font-weight: 400;
    overflow-wrap: anywhere;
  }

  strong {
    margin-right: 0.375rem;
    font-weight: 600;
  }
</style>
