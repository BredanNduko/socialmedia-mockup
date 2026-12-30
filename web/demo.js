// Stands in for the browser's connection to a server: links, forms and fetch go to the Go
// program running in this page. The address after # is the page of the forum that is open.
(() => {
  const SAVED = "forum-demo-db";
  const PERSON = "forum-demo-person";
  const page = document.getElementById("page");
  const who = document.getElementById("who");
  let cookie = "";
  let shown = "";

  const store = {
    get(key) { try { return localStorage.getItem(key); } catch { return null; } },
    set(key, value) { try { localStorage.setItem(key, value); } catch { /* it still works until the page is closed */ } },
    remove(key) { try { localStorage.removeItem(key); } catch { /* nothing was kept */ } },
  };

  const toText = (bytes) => {
    let text = "";
    for (let i = 0; i < bytes.length; i += 8192) text += String.fromCharCode(...bytes.subarray(i, i + 8192));
    return btoa(text);
  };
  const toBytes = (text) => Uint8Array.from(atob(text), (c) => c.charCodeAt(0));

  function save() {
    store.set(SAVED, toText(forumDB.export()));
    forumDB.run("PRAGMA foreign_keys = ON"); // exporting turns it off
  }

  async function send(method, address, { accept = "text/html", form = "" } = {}) {
    const answer = await forumApp.request(method, address, accept, form, cookie);
    cookie = answer.cookie;
    if (method === "POST") save();
    return answer;
  }

  function draw(html) {
    const next = new DOMParser().parseFromString(html, "text/html");
    document.title = next.title;
    next.querySelectorAll('a[href^="/"]').forEach((a) => {
      const [path, part] = a.getAttribute("href").split("#");
      a.setAttribute("href", "#" + path);
      if (part) a.dataset.part = part;
    });
    next.querySelector(".skip")?.remove();
    page.replaceChildren(...next.body.childNodes);
    if (next.body.dataset.category) page.dataset.category = next.body.dataset.category;
    else delete page.dataset.category;
    const name = page.querySelector(".plain")?.textContent.replace("Log out ", "") ?? "";
    let option = [...who.options].find((o) => o.textContent === (name || "a visitor"));
    if (!option) {
      who.querySelector("[data-new]")?.remove();
      option = new Option(name, "new");
      option.dataset.new = "";
      who.append(option);
    }
    option.selected = true;
    store.set(PERSON, option.value === "new" ? String(newest()) : option.value);
  }

  const newest = () => forumDB.exec("SELECT MAX(id) FROM users")[0].values[0][0];

  // open follows redirects like a browser, and leaves the last address after the #.
  async function open(method, address, form, part) {
    let answer = await send(method, address, { form });
    while (answer.status >= 300 && answer.status < 400) {
      address = answer.location;
      method = "GET";
      answer = await send("GET", address);
    }
    draw(answer.body);
    if (method === "GET") {
      shown = address;
      if (location.hash !== "#" + address) history.pushState(null, "", "#" + address);
    }
    const target = part && document.getElementById(part);
    if (target) target.scrollIntoView();
    else scrollTo(0, 0);
  }

  const wanted = () => (location.hash.startsWith("#/") ? location.hash.slice(1) : "/");

  addEventListener("popstate", () => { if (wanted() !== shown) open("GET", wanted()); });

  page.addEventListener("click", (event) => {
    const link = event.target.closest('a[href^="#/"]');
    if (!link || event.ctrlKey || event.metaKey || event.shiftKey) return;
    event.preventDefault();
    open("GET", link.getAttribute("href").slice(1), "", link.dataset.part);
  });

  // Runs after app.js, which handles likes itself.
  document.addEventListener("submit", (event) => {
    if (event.defaultPrevented) return;
    event.preventDefault();
    const form = event.target;
    open("POST", form.getAttribute("action"), new URLSearchParams(new FormData(form)).toString());
  });

  const realFetch = window.fetch.bind(window);
  window.fetch = async (address, options = {}) => {
    if (typeof address !== "string" || !address.startsWith("/")) return realFetch(address, options);
    const answer = await send(options.method ?? "GET", address, { accept: options.headers?.Accept });
    if (answer.status === 401) {
      await open("GET", JSON.parse(answer.body).login);
      return new Promise(() => {}); // the login page is open now, so the like button is gone
    }
    return new Response(answer.body, { status: answer.status });
  };

  who.addEventListener("change", () => {
    cookie = who.value === "0" ? "" : forumApp.signIn(who.value === "new" ? newest() : Number(who.value));
    const at = wanted();
    open("GET", /^\/(login|register)/.test(at) ? new URLSearchParams(at.split("?")[1]).get("next") || "/" : at);
  });

  document.getElementById("again").addEventListener("click", () => {
    store.remove(SAVED);
    store.remove(PERSON);
    history.replaceState(null, "", location.pathname);
    location.reload();
  });

  window.forumReady = () => {
    const person = Number(store.get(PERSON) ?? 1);
    if (person > 0 && person <= newest()) cookie = forumApp.signIn(person);
    who.disabled = false;
    save();
    open("GET", wanted());
  };

  (async () => {
    const SQL = await initSqlJs({ locateFile: (file) => file });
    const saved = store.get(SAVED);
    try {
      window.forumDB = new SQL.Database(saved ? toBytes(saved) : undefined);
      forumDB.run("PRAGMA foreign_keys = ON");
      forumDB.exec("SELECT COUNT(*) FROM sqlite_master");
    } catch {
      window.forumDB = new SQL.Database();
    }
    const go = new Go();
    const { instance } = await WebAssembly.instantiateStreaming(realFetch("app.wasm"), go.importObject);
    go.run(instance);
  })().catch((error) => {
    console.error(error);
    document.getElementById("status").textContent = "The forum could not start. Check your connection, then reload the page.";
  });
})();
