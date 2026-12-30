<script>
  async function loadPhotos() {
    const response = await fetch('/api/photos')
    if (!response.ok) throw new Error(`Serwer zwrócił ${response.status}`)
    return response.json()
  }
</script>

<main>
  <h1>Galeria weselna</h1>

  {#await loadPhotos()}
    <p>Wczytuję zdjęcia…</p>
  {:then photos}
    <p>{photos.length === 0 ? 'Nie ma jeszcze zdjęć.' : `Liczba zdjęć: ${photos.length}`}</p>
  {:catch}
    <p role="alert">Nie udało się wczytać zdjęć. Odśwież stronę.</p>
  {/await}
</main>

<style>
  main {
    max-width: 40rem;
    margin: 0 auto;
    padding: 2rem 1rem;
    font-family: system-ui, sans-serif;
  }
</style>
