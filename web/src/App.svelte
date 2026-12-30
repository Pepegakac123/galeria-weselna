<script>
  import Print from './Print.svelte'

  let dense = $state(false)
  let notice = $state('')

  async function loadPhotos() {
    const response = await fetch('/api/photos')
    if (!response.ok) throw new Error(`Serwer zwrócił ${response.status}`)
    return response.json()
  }
</script>

<main>
  <h1>Zdjęcia z&nbsp;wesela</h1>

  {#await loadPhotos()}
    <p class="message">Wczytuję zdjęcia…</p>
  {:then photos}
    {#if photos.length === 0}
      <div class="blank">
        <p>Koperta jest jeszcze pusta.</p>
        <p>Wrzuć pierwsze zdjęcie, a zobaczą je wszyscy goście.</p>
      </div>
    {:else}
      <dl>
        <div><dt>Odbitek</dt><dd>{photos.length}</dd></div>
        <div><dt>Gości</dt><dd>{new Set(photos.map((photo) => photo.guest)).size}</dd></div>
      </dl>
      <button class="view" onclick={() => (dense = !dense)}>
        {dense ? 'Pokaż duże odbitki' : 'Pokaż więcej naraz'}
      </button>
      <ul class={{ dense }}>
        {#each photos as photo (photo.id)}
          <li style:--ratio={photo.width / photo.height}><Print {photo} /></li>
        {/each}
      </ul>
    {/if}
  {:catch}
    <p class="message" role="alert">Nie udało się wczytać zdjęć. Odśwież stronę.</p>
  {/await}
</main>

<div class="stub">
  <p class="notice" role="status">{notice}</p>
  <button class="add" onclick={() => (notice = 'Dodawanie zdjęć włączymy wkrótce.')}>
    Dodaj swoje zdjęcia
  </button>
</div>

<style>
  main {
    max-width: 75rem;
    margin: 0 auto;
    padding: 1.875rem 1.25rem 10rem;
  }

  h1 {
    font-size: clamp(3rem, 14vw, 5rem);
    font-weight: 500;
    line-height: 0.95;
    letter-spacing: -0.015em;
    text-wrap: balance;
  }

  dl {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1.25rem;
    max-width: 30rem;
    margin-top: 1.25rem;
  }

  dl div {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    border-bottom: 1px solid;
  }

  dd {
    font-size: 1.5625rem;
    font-variant-numeric: tabular-nums;
  }

  .view {
    min-height: 2.75rem;
    margin-top: 0.5rem;
    text-decoration: underline;
    text-decoration-thickness: 1px;
    text-underline-offset: 0.25em;
    transition: text-decoration-thickness var(--ruch), color var(--ruch);
  }

  .view:hover {
    color: var(--odcinek-hover);
    text-decoration-thickness: 2px;
  }

  .view:active {
    color: var(--odcinek-active);
  }

  .view:focus-visible {
    outline: 2px solid var(--tusz);
    outline-offset: 4px;
  }

  ul {
    padding: 0;
    margin-top: 0.75rem;
    list-style: none;
  }

  li {
    width: 86%;
    margin-bottom: -0.75rem;
    rotate: -1.2deg;
  }

  li:nth-child(even) {
    margin-left: 14%;
    rotate: 1deg;
  }

  .dense {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(6.25rem, 1fr));
    gap: 0.5rem;
  }

  .dense li {
    width: auto;
    margin: 0;
    rotate: none;
  }

  .dense :global(figure) {
    padding: 0.3125rem;
  }

  .dense :global(img) {
    aspect-ratio: 1;
    object-fit: cover;
  }

  .dense :global(figcaption) {
    display: none;
  }

  .blank {
    max-width: 26rem;
    margin-top: 2.5rem;
    padding: 4.5rem 1.5rem;
    background: var(--odbitka);
    box-shadow: 0 10px 22px -12px var(--cien);
    rotate: -1.2deg;
  }

  .blank p:first-child {
    margin-bottom: 0.375rem;
    font-size: 1.75rem;
    line-height: 1.1;
  }

  .message {
    margin-top: 1.5rem;
  }

  .stub {
    position: fixed;
    inset: auto 0 0;
  }

  .notice:not(:empty) {
    width: fit-content;
    max-width: calc(100% - 2.5rem);
    margin: 0 auto 0.75rem;
    padding: 0.625rem 1rem;
    background: var(--odbitka);
    box-shadow: 0 10px 22px -12px var(--cien);
  }

  .add {
    display: block;
    width: 100%;
    padding: 2rem 1.25rem calc(1.75rem + env(safe-area-inset-bottom));
    background: var(--odcinek);
    color: var(--odbitka);
    font-size: 1.8125rem;
    font-weight: 600;
    line-height: 1.2;
    mask: radial-gradient(circle at 9px 0, #0000 4.5px, #000 5px) 0 0 / 18px 100%;
    transition: background-color var(--ruch);
  }

  .add:hover {
    background: var(--odcinek-hover);
  }

  .add:active {
    background: var(--odcinek-active);
  }

  .add:focus-visible {
    outline: 3px solid var(--odbitka);
    outline-offset: -0.875rem;
  }

  @media (min-width: 40rem) {
    ul:not(.dense) {
      display: flex;
      flex-wrap: wrap;
      gap: 2rem 1.5rem;
      margin-top: 1.25rem;
    }

    /* szerokość z proporcji zdjęcia wyrównuje wysokość w rzędzie */
    ul:not(.dense) li {
      flex: var(--ratio) 1 calc(var(--ratio) * 17rem);
    }

    /* zajmuje resztę ostatniego rzędu, żeby jedno zdjęcie się nie rozciągnęło */
    ul:not(.dense)::after {
      content: '';
      flex: 1000 1 0;
    }

    ul:not(.dense) li {
      width: auto;
      margin: 0;
    }

    .dense {
      grid-template-columns: repeat(auto-fill, minmax(9rem, 1fr));
    }
  }
</style>
