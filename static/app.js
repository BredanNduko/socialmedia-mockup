// Likes change on the spot. Without JavaScript the same button works by reloading the page.
document.addEventListener("submit", async (event) => {
  const form = event.target.closest(".like");
  if (!form) return;
  event.preventDefault();

  const button = form.querySelector("button");
  if (button.disabled) return;
  button.disabled = true;
  try {
    const response = await fetch(form.getAttribute("action"), { method: "POST", headers: { Accept: "application/json" } });
    const answer = await response.json();
    if (response.status === 401) {
      location.assign(answer.login);
      return;
    }
    button.setAttribute("aria-pressed", answer.liked);
    button.querySelector(".number").textContent = answer.like_count;
    button.classList.toggle("pop", answer.liked);
  } catch {
    form.submit();
  } finally {
    button.disabled = false;
    button.focus();
  }
});
