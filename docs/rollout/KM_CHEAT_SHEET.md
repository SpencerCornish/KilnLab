# Kiln master cheat sheet

One page. Print it, pin it by the kiln. **KM** = kiln master. Admins can do everything a KM can.

## The daily loop

| # | Who | What | Where |
|---|---|---|---|
| 1 | Member | Proposes a firing. It is **private**: only they and KMs see it | `/firings/new` |
| 2 | **You** | **Accept & take this firing** (or **Decline** with a reason). Accepting makes you the owner and posts the card | Home → "Waiting for a kiln master" |
| 3 | **You** | **Approve** or **Decline** each request for space (add a note if you like) | The firing page |
| 4 | Automatic | Noon the day before, requests close. You get a DM only if the firing is under-filled | |
| 5 | Automatic | 8am on the day: "it's today" DM | |
| 6 | **You** | Scan the **kiln QR** → **START FIRING** | `/kiln` |
| 7 | Automatic | The card moves to Cooling (no message) | |
| 8 | Automatic | "🧊 Cooled — ready to unload" thread reply and DM | |
| 9 | **Anyone** | **Unloaded: ready for pickup**. Everyone with work in it gets a DM | `/kiln` |

Four taps by people: **Propose → Accept → START → Unloaded.**

## What each DM means

| DM says | Meaning | You do |
|---|---|---|
| 🆕 *Sam proposed …* | New private proposal. Every KM is told | Accept or Decline |
| 📩 *Alice requested 10% …* | Someone wants space. Only the owner is told (every KM if nobody owns it) | Approve or Decline |
| Needs a kiln master / dropped | A firing has no owner | Open it → **Take this firing** |
| Under-filled | Requests closed below the studio threshold (default 50%) | Hold it, or let it run |
| 🌅 *… is today* | Firing day | Be ready to START |
| Missed start | Day ended, nobody started it | START it, or Cancel / Reschedule |
| 🧊 *has cooled* | Ready to unload | Unload it (or ask someone to) |
| Missed unload | Still not unloaded well after ready | Unload it. If still ignored, every KM and admin is told |
| *Joined by …* / 🔥 *Back on* | A held firing got a matching proposal and is back on | Check the new day |

You are never DMed about your own action.

## Buttons and who can press them

| Button | Who |
|---|---|
| Propose | Anyone signed in. Members need 48h notice; KMs don't |
| Request space | Members (not on their own proposal) |
| Accept & take / Decline a proposal | Any KM |
| Take this firing / Take over | Any KM |
| Drop this firing, Change profile | The owner (or an admin) |
| Approve / Decline requests | Any KM |
| Put on hold, Release, Reschedule, Cancel | Any KM |
| Set fullness, Close or Reopen requests | Any KM |
| **START FIRING** | Any KM |
| **Unloaded: ready for pickup** | Anyone signed in |
| Fix a recorded time | Any KM (History → **Fix**) |
| Settings, profiles, blackouts, QR | Admins only |

## If X, then Y

| If … | Then … |
|---|---|
| Someone proposes something you can't run | **Decline** and say why. They get the reason by DM. |
| You can't do a firing you accepted | **Drop this firing**. It stays announced and open; every KM is told. |
| You see a firing that "Needs a kiln master" | Open it → **Take this firing** |
| Another KM is on it but you must run it | **Take over from …** (they get a DM) |
| A request has the wrong cone or may not fit | Read the warning on the request. Approve with a note, or Decline. It is never auto-declined. |
| A firing is too small to be worth running | **Put on hold** with a reason. A matching proposal (same kiln, type and cone) will join it and set its new day. |
| A held firing is ready to go again | **Release hold** |
| You forgot to tap START | START anyway and set the real time (back-dating up to 7 days is fine) |
| The kiln ran longer or shorter than the estimate | History → **Fix** on the start time. Cooling and "ready" times follow. |
| A pending request was never decided | It stays pending forever and the person isn't told. Decide before START. |
| It's still not unloaded the next day | Unload it, or it assumes done after ~29 hours (silently) |
| Nobody accepts a proposal by the end of its day | It is declined automatically and the proposer is told |
| The date clashes ("day already booked") | A firing books its day **and the next**. Pick a day two or more days away. Blackouts and this rule apply to KMs too. |
| Something looks wrong | Tell an admin. They can check `/admin` → Notifications. |

## Good to know

- A **full** firing (100% when accepted) is booked as "Full" but never announced.
- Automatic steps run every 5 minutes, so they can lag a little.
- Only **approved** requests count toward fullness.
- Cooling is an estimate. Anyone may unload early; the confirm screen warns them.
