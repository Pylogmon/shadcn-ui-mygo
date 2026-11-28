package gallery

// Transcript text and supplied IDs from the pinned Message Scroller examples.
// See docs/upstream.json for the exact sources.

var scrollerCommandRows = []scrollerSourceRow{
	{id: "command-activation", text: "We're seeing activation dip after workspace creation. Can you help me find the likely step?", user: true, anchor: true},
	{id: "commands-2", text: "The sharpest drop is between creating the workspace and inviting the first teammate.\n\nWorkspace creation is still healthy, but the invite step is where users pause. That suggests the product is asking for collaboration before the user has enough confidence in the workspace."},
	{id: "command-compare", text: "What should I compare before we change the onboarding flow?", user: true, anchor: true},
	{id: "commands-4", text: "Compare three cohorts:\n\n1. Users who choose a template before inviting teammates.\n2. Users who start from a blank workspace.\n3. Users who skip invites and return within 24 hours.\n\nIf template users invite faster, the fix is probably better first-run guidance rather than a louder invite prompt."},
	{id: "command-experiment", text: "Can you turn that into an experiment?", user: true, anchor: true},
	{id: "commands-6", text: "Yes. Create a variant that shows a short checklist after workspace creation:\n\n- Pick a template.\n- Add one project detail.\n- Invite a teammate when the workspace has context.\n\nMeasure first invite completion, 24-hour return rate, and whether teams create a second project."},
	{id: "command-risk", text: "What's the risk if we delay the invite prompt?", user: true, anchor: true},
	{id: "commands-8", text: "The main risk is reducing team creation for accounts that already know who they want to invite.\n\nTo protect that path, keep the invite action visible in the header and only change the primary empty-state guidance. That gives confident teams a direct route without forcing uncertain users through the invite step too early."},
}

var scrollerOutlineRows = []scrollerSourceRow{
	{id: "vis-brief", text: "Review the incident handoff and tell me what to read first.", user: true, anchor: true},
	{id: "visibility-2", text: "Start with the summary and the impact section. The regression affected the upload queue, but the recovery path completed for every queued job."},
	{id: "vis-impact", text: "What was the customer impact?", user: true, anchor: true},
	{id: "visibility-4", text: "Impact was limited to delayed processing.\n\nNo records were dropped, and the reconciliation worker confirmed each retry batch. Support saw confusion from two customers, but there were no checkout or billing errors."},
	{id: "vis-actions", text: "What actions are open?", user: true, anchor: true},
	{id: "visibility-6", text: "Keep the retry window enabled until the next deploy, then add a queue-depth alert as the long-term fix.\n\nThe alert should fire on sustained queue growth, not a single short spike."},
	{id: "vis-checklist", text: "Give me the follow-up checklist.", user: true, anchor: true},
	{id: "visibility-8", text: "After that, compare the queue recovery graph with the deploy timeline so the handoff shows exactly when processing returned to baseline. That makes it easier for support and engineering to answer the same customer questions without re-reading the whole incident thread.\n\nI would also add a short owner note beside each follow-up item. The checklist is small, but ownership keeps the retry-window decision, alert tuning, and support macro from drifting into separate follow-up conversations.\n\nKeep the retry window enabled until the next deploy, then add a queue-depth alert as the long-term fix.\n\nThe alert should fire on sustained queue growth, not a single short spike."},
}

var scrollerHistoryRows = []scrollerSourceRow{
	{id: "load-history-1", text: "Can you summarize the incident channel?", user: true, anchor: true},
	{id: "load-history-2", text: "The first alert was a delayed export job. It started backing up around 09:42 UTC and triggered the warning once the retry queue crossed the threshold.\n\nNo customer-facing checkout paths were affected, but exports for larger workspaces were running about 12 minutes behind."},
	{id: "load-history-3", text: "Was checkout affected?", user: true, anchor: true},
	{id: "load-history-4", text: "No checkout errors were reported. Payment authorization, order creation, and confirmation emails stayed inside their normal latency bands.\n\nThe only elevated metric was export queue depth, which maps to analytics downloads instead of checkout."},
	{id: "load-history-5", text: "What changed in the last deploy?", user: true, anchor: true},
	{id: "load-history-6", text: "Only the export queue worker changed. The deploy moved large CSV jobs onto the shared retry policy, which made each failed attempt hold a worker slot longer than before.\n\nThe app deploy did not include checkout, pricing, or billing API changes."},
	{id: "load-history-7", text: "Do we need to roll back?", user: true, anchor: true},
	{id: "load-history-8", text: "Not yet. Queue depth is recovering after we reduced retry concurrency, and the oldest pending job is now under five minutes old.\n\nKeep rollback ready if the queue starts climbing again, but the current trend points toward recovery."},
	{id: "load-history-9", text: "Keep watching for customer-visible issues.", user: true, anchor: true},
	{id: "load-history-10", text: "I will watch the queue and support tags for another 15 minutes. I am tracking export failures, delayed download requests, and any support thread that mentions missing reports.\n\nIf those stay quiet through the next batch window, we can close this as an internal degradation."},
}

var scrollerDemoRows = []scrollerSourceRow{
	{id: "demo-1", text: "I'm building a chat for our app and the scroll behavior is driving me nuts. Every time the AI streams a reply, the whole thread jumps around.", user: true, anchor: true},
	{id: "demo-2", text: "That's the classic streaming scroll problem. Wrap your message list in `MessageScroller` and turn on `autoScroll` — the viewport pins to the bottom as tokens arrive, so users always see the latest text land in place.\n\nThe important part: it only auto-scrolls while the reader is already at the bottom. The moment they scroll up to read something earlier, auto-scroll backs off and their position is preserved. You get smooth streaming without fighting the user's intent."},
	{id: "demo-3", text: "Okay, but when someone sends a new message the view still feels jarring — like the whole conversation reloads from the top.", user: true, anchor: true},
	{id: "demo-4", text: "MessageScrollerItem fixes that with turn anchoring. Set `scrollAnchor` on the turn that should settle near the top instead of blindly snapping to the document bottom.\n\nIt also leaves a small peek of the previous exchange visible above the anchor, so context isn't lost. The reply starts in view without that disorienting jump you get from a plain overflow container."},
	{id: "demo-5", text: "And if they've scrolled up to re-read an older answer? I don't want to yank them back down.", user: true, anchor: true},
	{id: "demo-6", text: "You won't. Auto-scroll only runs when the viewport is already pinned to the bottom, so scrolling up is a deliberate opt-out — their place in the thread stays put even as new tokens keep arriving below.\n\nWhen there is content they haven't seen yet, `MessageScrollerButton` appears at the bottom of the viewport. One tap jumps them back to the newest message and re-engages auto-scroll. Same pattern as Slack or iMessage: quiet when you're caught up, helpful when you're not."},
	{id: "demo-7", text: "Last one — does this work with assistive tech?", user: true, anchor: true},
	{id: "demo-8", text: "`MessageScrollerContent` sets `role=\"log\"` and `aria-relevant=\"additions\"` by default, so screen readers announce new messages as they stream in.\n\nThe scroll button is a real `<button>` with an sr-only label, and it's removed from the tab order when you're already at the bottom — no ghost focus stops."},
}

var scrollerCreateRows = []scrollerSourceRow{
	{id: "example-1", text: "Hello there!", user: true, anchor: true},
	{id: "example-2", text: "Hey, how's it going?"},
	{id: "example-3", text: "I'm prototyping an AI chat surface for our product docs.\n\nCan you sketch a sensible component breakdown and call out anything I'd regret baking into v1?", user: true, anchor: true},
	{id: "example-4", text: "## Recommended layout\n\nTreat the chat as three layers so scrolling and the composer never fight each other:\n\n| Layer | Responsibility |\n| --- | --- |\n| **Shell** | Card or page frame, title, status indicator |\n| **Transcript** | `overflow-y-auto` message list |\n| **Composer** | Input group, send, stop |\n\n### Message rendering\n\n- **User messages**: right-aligned, muted background, `max-w-[80%]`.\n- **Assistant messages**: full width within the column; use `whitespace-pre-wrap` for text.\n\n### Suggested component split\n\n```tsx\n<ChatCard>\n  <ChatHeader status={status} />\n  <ChatTranscript messages={messages} />\n  <ChatComposer onSubmit={sendMessage} onStop={stop} />\n</ChatCard>\n```\n\n### v1 pitfalls to avoid\n\n1. **Inlining transport logic in the UI** — keep scripted/demo transport beside your example, not inside shared components.\n2. **Fixed transcript height without `overflow-hidden`** — parent must clip, child must scroll, or the composer jumps.\n3. **Not giving the scroller a ref or auto-scroll flag** — long replies should stay pinned to the bottom unless the user scrolls up.\n\n### Practical next step\n\nStart with plain `whitespace-pre-wrap` text to validate spacing and scroll behavior. Once the transcript feels right, you can swap assistant text rendering to a richer renderer if you need it.\n\nWant me to walk through auto-scroll vs. manual scroll-to-bottom next?"},
	{id: "example-5", text: "What about message spacing when one reply is short and the next is really long?", user: true, anchor: true},
	{id: "example-6", text: "Good question. The scroll container should own vertical rhythm, not individual bubbles.\n\nUse a consistent `gap` on the message list (something like `gap-4` or `gap-6`) so short and long messages sit on the same grid. For assistant replies that span many paragraphs, keep everything in one bubble rather than splitting on every line break — otherwise the transcript feels choppy when you're skimming.\n\nWhen a long reply streams in, pin the viewport to the bottom with `MessageScroller autoScroll` until the user scrolls up. If they've scrolled away, show a scroll-to-bottom affordance instead of yanking them back mid-read.\n\nThat's usually enough for v1. Fancy diff animations or per-paragraph fade-ins can wait until you've validated that the base scroll + composer layout holds up on real devices."},
	{id: "example-7", text: "Thanks, that helps.", user: true, anchor: true},
	{id: "example-8", text: "Happy to help — send another message when you're ready to keep stepping through the demo."},
}

var scrollerAnimationRows = []scrollerSourceRow{
	{id: "animation-1", text: "Can user messages pop in like iMessage without breaking anchoring?", user: true, anchor: true},
	{id: "animation-2", text: "Yes. Animate the user row with transform and opacity, and let the assistant response stream normally below it.\n\nThat keeps the row measurement predictable while still giving the newly sent bubble a more tactile entrance."},
	{id: "animation-3", text: "What makes the animation feel more like iMessage?", user: true, anchor: true},
	{id: "animation-4", text: "Use a quick spring from the trailing edge: a little scale, a small upward move, and no layout animation.\n\nThe bubble feels tactile, but the measured row stays predictable, so anchoring and auto-scroll do not have to fight a changing layout."},
	{id: "animation-5", text: "Can I switch between presets while testing the same thread?", user: true, anchor: true},
	{id: "animation-6", text: "Yes. Keep the conversation in place while you change the preset, then send the next message to compare the new entrance against the same context.\n\nThat makes it easier to judge the difference between a subtle fade, a snappy pop, and a more dramatic 3D tilt without rebuilding the scenario each time."},
}

var scrollerOpeningRows = []scrollerSourceRow{
	{id: "open-1", text: "This is the first message the user sent in the conversation.", user: true, anchor: true},
	{id: "open-2", text: "Workspace creation rose 8%, but first invite completion only rose 2%."},
	{id: "open-3", text: "This is the last message the user sent in the conversation.", user: true, anchor: true},
	{id: "open-4", text: "Start with the invite step. Teams are creating workspaces but waiting to add collaborators.\n\nRecommended follow-up:\n\n1. Compare invite drop-off by account size.\n2. Check whether users who skip invites still return within 24 hours.\n3. Review the empty-state copy on the first project screen.\n4. Segment activation by template, since template users may not need invites right away.\n\nIf that pattern holds, the next experiment should make collaboration useful earlier instead of prompting for invites harder."},
}

var scrollerAnchoringRows = []scrollerSourceRow{
	{id: "anchor-1-user", text: "Can you show me how anchoring behaves when a new prompt starts the turn?", user: true, anchor: true},
	{id: "anchor-1-assistant", text: "Append the user prompt first, then append the assistant response. With User selected, the prompt settles near the top and the assistant response fills in below it."},
	{id: "anchor-2-user", text: "What changes when assistant messages are the anchor?", user: true, anchor: true},
	{id: "anchor-2-assistant", text: "Now each assistant response is the item `MessageScroller` keeps in view. This is useful when the reply is the moment you want readers to land on after each turn."},
	{id: "anchor-3-user", text: "Can I switch roles and keep adding turns?", user: true, anchor: true},
	{id: "anchor-3-assistant", text: "Yes. The next appended message with the selected role becomes the anchor, so you can compare user and assistant anchoring without resetting the demo."},
}
