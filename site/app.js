(() => {
  const data = window.LINGBOX_DATA;
  const proto = "https://";
  const repoUrl = proto + "github.com/" + data.repoSlug;
  const rawInstallUrl = proto + "raw.githubusercontent.com/" + data.repoSlug + "/master/install.sh";

  const state = {
    lang: localStorage.getItem("lingbox_lang") || "zh",
    demoId: data.demos[0].id,
    installTab: "brew",
    cat: "all",
    query: ""
  };

  const t = (key) => data.i18n[state.lang][key] || key;

  function showToast(msg) {
    const el = document.getElementById("toast");
    el.textContent = msg;
    el.classList.add("show");
    clearTimeout(showToast._timer);
    showToast._timer = setTimeout(() => el.classList.remove("show"), 1600);
  }

  async function copyText(text) {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      const ta = document.createElement("textarea");
      ta.value = text;
      document.body.appendChild(ta);
      ta.select();
      document.execCommand("copy");
      ta.remove();
    }
    showToast(t("copied"));
  }

  function getInstallCmd(tab) {
    if (tab === "script") {
      return `curl -fsSL ${rawInstallUrl} | bash`;
    }
    return data.installCmds[tab];
  }

  function bindLinks() {
    document.querySelectorAll("[data-repo-link]").forEach((el) => {
      const path = el.getAttribute("data-repo-link") || "";
      el.setAttribute("href", repoUrl + path);
    });
    const docsPath = state.lang === "zh" ? "/blob/master/docs/commands.md" : "/blob/master/docs/commands_en.md";
    document.querySelectorAll("[data-docs-link]").forEach((el) => {
      el.setAttribute("href", repoUrl + docsPath);
    });
  }

  function renderI18n() {
    document.documentElement.lang = state.lang === "zh" ? "zh-CN" : "en";
    document.title = t("pageTitle");
    document.querySelectorAll("[data-i18n]").forEach((el) => {
      const key = el.getAttribute("data-i18n");
      el.textContent = t(key);
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => {
      el.setAttribute("placeholder", t(el.getAttribute("data-i18n-placeholder")));
    });
    const version = window.LINGBOX_VERSION || "v0.15.0";
    const vp = document.getElementById("version-pill");
    if (vp) vp.textContent = version;
    bindLinks();
  }

  function renderTerminal() {
    const tabsEl = document.getElementById("terminal-tabs");
    const bodyEl = document.getElementById("terminal-body");
    const active = data.demos.find((d) => d.id === state.demoId) || data.demos[0];

    tabsEl.innerHTML = data.demos
      .map(
        (d) =>
          `<button type="button" class="term-tab ${d.id === active.id ? "active" : ""}" data-demo="${d.id}">${d.label}</button>`
      )
      .join("");

    bodyEl.innerHTML = `<pre>${active.lines.join("\n")}</pre>`;

    const copyBtn = document.getElementById("terminal-copy-btn");
    copyBtn.textContent = t("copy");
    copyBtn.onclick = () => copyText(active.copyCmd);

    tabsEl.querySelectorAll("[data-demo]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.demoId = btn.getAttribute("data-demo");
        renderTerminal();
      });
    });
  }

  function renderHighlights() {
    const grid = document.getElementById("highlights-grid");
    grid.innerHTML = data.highlights
      .map((item) => {
        const copy = item[state.lang];
        return `
          <article class="feature-card">
            <div class="card-top">
              <div class="card-icon" aria-hidden="true">${item.icon}</div>
              <span class="card-alias">${item.alias}</span>
            </div>
            <h3>${copy.title}</h3>
            <p>${copy.desc}</p>
            <div class="card-cmd">
              <span>${item.cmd}</span>
              <button type="button" class="copy-btn" data-copy="${item.cmd.replace(/"/g, "&quot;")}">${t("copy")}</button>
            </div>
          </article>
        `;
      })
      .join("");
  }

  function renderFilters() {
    const labels = t("catLabels");
    const cats = ["all", "encoding", "format", "network", "terminal", "china", "generator"];
    const wrap = document.getElementById("filter-pills");
    wrap.innerHTML = cats
      .map(
        (c) =>
          `<button type="button" class="filter-pill ${state.cat === c ? "active" : ""}" data-cat="${c}">${labels[c]}</button>`
      )
      .join("");

    wrap.querySelectorAll("[data-cat]").forEach((btn) => {
      btn.addEventListener("click", () => {
        state.cat = btn.getAttribute("data-cat");
        renderFilters();
        renderCommands();
      });
    });
  }

  function renderCommands() {
    const tbody = document.getElementById("cmd-tbody");
    const emptyEl = document.getElementById("cmd-empty");
    const labels = t("catLabels");
    const q = state.query.trim().toLowerCase();

    const filtered = data.commands.filter((c) => {
      if (state.cat !== "all" && c.cat !== state.cat) return false;
      if (!q) return true;
      return (
        c.cmd.toLowerCase().includes(q) ||
        c.alias.toLowerCase().includes(q) ||
        c.ex.toLowerCase().includes(q) ||
        c.zh.toLowerCase().includes(q) ||
        c.en.toLowerCase().includes(q)
      );
    });

    if (filtered.length === 0) {
      tbody.innerHTML = "";
      emptyEl.hidden = false;
      return;
    }

    emptyEl.hidden = true;
    tbody.innerHTML = filtered
      .map(
        (c) => `
          <tr>
            <td><span class="alias-chip">${c.alias}</span></td>
            <td><span class="cmd-name">${c.cmd}</span></td>
            <td><span class="cat-tag">${labels[c.cat]}</span></td>
            <td>${c[state.lang]}</td>
            <td>
              <div class="example-cell">
                <code>${c.ex}</code>
                <button type="button" class="copy-btn" data-copy="${c.ex.replace(/"/g, "&quot;")}">${t("copy")}</button>
              </div>
            </td>
          </tr>
        `
      )
      .join("");
  }

  function renderInstall() {
    const codeEl = document.getElementById("install-code");
    const noteEl = document.getElementById("install-note");
    const copyBtn = document.getElementById("install-copy-btn");
    const cmd = getInstallCmd(state.installTab);

    codeEl.textContent = cmd;
    copyBtn.textContent = t("copy");
    copyBtn.onclick = () => copyText(cmd);

    const noteKey =
      state.installTab === "brew"
        ? "noteBrew"
        : state.installTab === "script"
        ? "noteScript"
        : "noteSource";
    noteEl.textContent = t(noteKey);

    document.querySelectorAll(".install-tab").forEach((btn) => {
      btn.classList.toggle("active", btn.getAttribute("data-install-tab") === state.installTab);
    });

    const quickCode = document.getElementById("hero-install-code");
    const quickBtn = document.getElementById("hero-install-copy");
    const heroCmd = "brew install wgzhao/tap/lingbox";
    quickCode.innerHTML = `<span class="prompt">$</span>${heroCmd}`;
    quickBtn.textContent = t("copy");
    quickBtn.onclick = () => copyText(heroCmd);
  }

  function renderAll() {
    renderI18n();
    renderTerminal();
    renderHighlights();
    renderFilters();
    renderCommands();
    renderInstall();
  }

  document.addEventListener("click", (e) => {
    const btn = e.target.closest("[data-copy]");
    if (btn) copyText(btn.getAttribute("data-copy"));
  });

  document.getElementById("lang-toggle").addEventListener("click", () => {
    state.lang = state.lang === "zh" ? "en" : "zh";
    localStorage.setItem("lingbox_lang", state.lang);
    renderAll();
  });

  document.getElementById("cmd-search").addEventListener("input", (e) => {
    state.query = e.target.value;
    renderCommands();
  });

  document.querySelectorAll(".install-tab").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.installTab = btn.getAttribute("data-install-tab");
      renderInstall();
    });
  });

  renderAll();
})();
