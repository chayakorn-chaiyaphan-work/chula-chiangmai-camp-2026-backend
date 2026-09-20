package liffdev

import (
	"bytes"
	"html/template"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	page []byte
}

func NewHandler(liffID string) (*Handler, error) {
	var page bytes.Buffer
	if err := pageTemplate.Execute(&page, struct{ LIFFID string }{LIFFID: liffID}); err != nil {
		return nil, err
	}
	return &Handler{page: page.Bytes()}, nil
}

func (h *Handler) Page(c fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set("X-Robots-Tag", "noindex, nofollow")
	return c.Send(h.page)
}

var pageTemplate = template.Must(template.New("liff-dev").Parse(`<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>LIFF sign-in check</title>
  <style>
    :root {
      color-scheme: light;
      font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      background: #f4f6f5;
      color: #17211c;
    }
    * { box-sizing: border-box; }
    body { margin: 0; min-height: 100vh; display: grid; place-items: center; padding: 24px; }
    main { width: min(100%, 560px); background: #fff; border: 1px solid #d8dfdb; border-radius: 8px; padding: 28px; box-shadow: 0 16px 48px rgba(23, 33, 28, .09); }
    header { display: flex; align-items: center; gap: 14px; margin-bottom: 24px; }
    .mark { display: grid; place-items: center; width: 44px; height: 44px; border-radius: 8px; background: #06c755; color: #fff; font-size: 13px; font-weight: 800; }
    h1 { margin: 0; font-size: 22px; line-height: 1.2; letter-spacing: 0; }
    #status { margin: 5px 0 0; color: #59645e; font-size: 14px; }
    .actions { display: flex; flex-wrap: wrap; gap: 10px; }
    button { min-height: 42px; border: 1px solid #bac4be; border-radius: 6px; padding: 0 16px; background: #fff; color: #17211c; font: inherit; font-weight: 700; cursor: pointer; }
    button.primary { border-color: #06c755; background: #06c755; color: #fff; }
    button:disabled { cursor: not-allowed; opacity: .45; }
    section { margin-top: 22px; border-top: 1px solid #e3e8e5; padding-top: 20px; }
    pre { margin: 0; overflow: auto; max-height: 340px; padding: 16px; border-radius: 6px; background: #101713; color: #d9f8e5; font: 12px/1.6 ui-monospace, SFMono-Regular, Consolas, monospace; white-space: pre-wrap; overflow-wrap: anywhere; }
    .error { color: #b42318; }
  </style>
</head>
<body>
  <main>
    <header>
      <span class="mark">LIFF</span>
      <div>
        <h1>LINE sign-in check</h1>
        <p id="status">Initializing...</p>
      </div>
    </header>
    <div class="actions">
      <button id="sign-in" class="primary" disabled>Sign in with LINE</button>
      <button id="load-profile" disabled>Load /me</button>
      <button id="end-session" disabled>End backend session</button>
    </div>
    <section id="result" hidden><pre id="output"></pre></section>
  </main>
  <script src="https://static.line-scdn.net/liff/edge/2/sdk.js"></script>
  <script>
    const LIFF_ID = {{.LIFFID}};

    const statusNode = document.getElementById("status");
    const resultNode = document.getElementById("result");
    const outputNode = document.getElementById("output");
    const signInButton = document.getElementById("sign-in");
    const profileButton = document.getElementById("load-profile");
    const endSessionButton = document.getElementById("end-session");

    function setStatus(message, isError = false) {
      statusNode.textContent = message;
      statusNode.classList.toggle("error", isError);
    }

    function show(value) {
      resultNode.hidden = false;
      outputNode.textContent = JSON.stringify(value, null, 2);
    }

    async function parseResponse(response) {
      const payload = await response.json().catch(() => ({}));
      if (!response.ok) {
        throw new Error(payload.error?.message || "Request failed with status " + response.status);
      }
      return payload.data;
    }

    async function loadProfile() {
      const response = await fetch("/me", {
        credentials: "include"
      });
      const profile = await parseResponse(response);
      show(profile);
      setStatus("Authenticated with LINE and backend");
    }

    async function authenticate() {
      setStatus("Verifying ID token...");
      const idToken = liff.getIDToken();
      if (!idToken) throw new Error("LIFF did not provide an ID token. Check the openid scope.");

      const response = await fetch("/auth/line", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify({ idToken })
      });
      await parseResponse(response);
      profileButton.disabled = false;
      endSessionButton.disabled = false;
      await loadProfile();
    }

    signInButton.addEventListener("click", async () => {
      try {
        if (!liff.isLoggedIn()) {
          liff.login({ redirectUri: window.location.href });
          return;
        }
        await authenticate();
      } catch (error) {
        setStatus(error.message, true);
      }
    });

    profileButton.addEventListener("click", async () => {
      try { await loadProfile(); } catch (error) { setStatus(error.message, true); }
    });

    endSessionButton.addEventListener("click", async () => {
      try {
        const response = await fetch("/auth/logout", {
          method: "POST",
          credentials: "include"
        });
        if (!response.ok) await parseResponse(response);
        profileButton.disabled = true;
        endSessionButton.disabled = true;
        resultNode.hidden = true;
        setStatus("Backend session ended");
      } catch (error) {
        setStatus(error.message, true);
      }
    });

    (async () => {
      try {
        await liff.init({ liffId: LIFF_ID });
        signInButton.disabled = false;
        if (liff.isLoggedIn()) await authenticate();
        else setStatus("Ready to sign in");
      } catch (error) {
        setStatus(error.message, true);
      }
    })();
  </script>
</body>
</html>`))
