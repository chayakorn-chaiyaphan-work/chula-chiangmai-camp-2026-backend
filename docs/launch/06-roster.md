# 6. Initial data and launch

Rehearse on staging with synthetic data. Use real data only in the approved production environment. Keep roster files out of Git and restrict access to authorized organizers.

- [ ] Confirm administrator accounts, camp name, dates, emergency number, feature flags, score visibility and check-in rounds.
- [ ] Import groups first using code, name and optional color. Existing group codes are rejected. Use group management to edit them. Confirm codes match the source files.
- [ ] Download fresh XLSX templates from GET /admin/imports/template using type groups, staff, participants or faculty_results. Use first worksheet and preserve exact header order. UTF-8 CSV with the same headers is also accepted. Quote cells containing commas, including combined department codes. See [department codes](departments.md).
- [ ] Prepare staff (16 columns). Reconcile the reported 124 staff and 18 departments against the approved list. Resolve mentor conflicts before commit.
- [ ] Prepare participants (15 columns). Keep phone numbers as text. Verify N001–N999 and P001–P999 codes or enable automatic generation. Never reassign retired codes.
- [ ] Preview each file, fix errors, review counts and commit once. Repeat preview after changes. Verify sample profiles, group assignment, allergy fields and exported codes. Distribute QR codes privately.
- [ ] Configure main schedule, special activities, points, deadlines, evidence types and announcement audiences. Verify drafts remain hidden.
- [ ] Prepare faculty_results (code, faculty1, faculty2, faculty3) after participant codes exist. Verify hidden results before reveal and simultaneous release at the agreed Bangkok time.
- [ ] Reconcile final counts and test attendance, emergency contacts and admin recovery. Confirm support contacts, launch approval and post-camp retention owner.

**Exit** Record anonymized totals and release sign-off. Keep personal data and QR exports out of the launch log.
