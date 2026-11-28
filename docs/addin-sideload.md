# Sideloading the Outlook add-in

The add-in is a Svelte + Vite task pane (`addin/`). Gmail add-ons are out of scope (they need Google Apps Script).

## 1. Serve the task pane over HTTPS

```powershell
cd addin
pnpm install
pnpm dev        # https://localhost:3000/addin/taskpane.html (self-signed cert; accept it once in the browser)
```

`pnpm dev` proxies `/api` to the Go API on `localhost:8080` (`scripts/dev-up.sh` starts it).
For a cloud deployment, change every `https://localhost:3000` in `addin/manifest.xml` to the CloudFront domain printed by `scripts/deploy.sh`; the task pane is served at `/addin/taskpane.html` on the same origin as the API.

## 2. Sideload into Outlook on the web

1. Open https://outlook.office.com and open any message.
2. Select **… (More actions) → Get Add-ins → My add-ins → Custom add-ins → Add a custom add-in → Add from file**.
3. Choose `addin/manifest.xml`, accept the warning.
4. Open a drill email (from the Mailpit relay or a real mailbox that received the message) and click **Report phishing** in the ribbon.

The pane reads the message headers `X-Drill-Campaign` and `X-Drill-Recipient` with `getAllInternetHeadersAsync` (Mailbox 1.8) and posts them to `POST /api/reports`.

## 3. No Outlook? Mock mode

`/addin/taskpane.html?mock=1&campaign=<id>&recipient=<employee id>` runs the same pane without Office.js. Playwright uses it for the end-to-end test.
