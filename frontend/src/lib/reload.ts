/** An object, because jsdom does not let tests replace `window.location.reload()`. */
export const Seite = {
  neuLaden: (): void => {
    window.location.reload()
  },
}
