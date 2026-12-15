# 4. LINE integration

- [ ] Verify ownership of the Login and Messaging API channels and the correct provider for each environment. Keep staging users separate.
- [ ] Configure the LIFF endpoint at the HTTPS origin, enable openid and build with the matching VITE_LIFF_ID. Set the webhook to /api/line/webhook and verify delivery and signature validation.
- [ ] Test real iOS and Android LINE sessions, external browser login, refresh, logout and session expiry. Verify cookie persistence across the /api proxy.
- [ ] Test N001 preview, cancel, confirm, repeat claim, expired preview and admin unlink. Confirm no contact or health data appears during preview. Document the remaining identity risk of self-confirmation.
- [ ] Verify approved staff enrollment and department access. A P code is an attendance identifier. It must not grant privileged access by itself.
- [ ] Send an approved test announcement to a staging-only audience. Verify targeting, delivery state, retry and cancellation. Confirm excluded accounts receive nothing.
- [ ] Test Rich Menu links for participants, staff and admins. Confirm all destinations load directly and enforce role access.

**Exit** Record device coverage and expected versus actual results. Never include ID tokens, cookies or real contact details.
