# Moving out: work breakdown

Exercise: *Keep Calm And Carry On — Thirty tasks to move out*.

## Scenario

- Leaving a **furnished studio** in city A for a **furnished studio** in city B, about 4h30 away by train.
  Nothing big to move: kitchenware, decorations, books, bedding, clothes, cleaning kit.
- Belongings are split between four destinations: **new studio**, **family home** (1h by car from
  the studio), a **stopover** (a friend's place on the way to city B, where things can be left), and
  **give away / bin**.
- No car. Every trip to city B is by train, alone. The family drives the car when one is needed.
- **Constraint you cannot negotiate:** the key handover. Miss the slot and you pay another month of
  rent.

## Calendar

All dates are relative to **H**, the key handover: a **Wednesday at 14:00**.

| Day | Fixed event |
| --- | ----------- |
| H − 28 at the latest | Landlord receives the notice (one-month notice period) |
| H − 20 (Thu) | Three-week window opens |
| H − 11 / H − 10 (Sat–Sun) | Family weekend: car trip to the family home |
| H − 5 (Fri) → H − 3 (Sun) | Long weekend: stop at the family home, then on to the stopover with the kitchen bags |
| H − 1 (Tue) | Last night in the studio is H − 2; sleep at the family home from then on |
| **H (Wed), 14:00** | **Check-out inspection and key handover** |
| H + 1 (Thu) or H + 2 (Fri) | Train to city B, collect the new keys |
| after H + 6 | New commitment in city B starts; stopover things fetched the next weekend |

### Assumptions

- The family is free every weekend, on Wednesday afternoons, and on Fridays if asked.
- The new lease is already signed when the window opens.
- Kitchenware leaves at H − 5, so meals from then on are ready meals.

## Tasks

Effort tasks last at most half a day (4h). Rows marked ⏳ are **waits**: time passes, but nobody
works on them. They keep their real elapsed duration because they still sit on chains.

**Bold rows** form the critical path.

| Task | Duration | Predecessors |
| ---- | -------- | ------------ |
| **T1 · Re-read the lease: notice terms, check-out rules** | **1h** | **—** |
| T2 · Agree dates with the family (car weekend, Friday stop, handover) | 1h | — |
| **T3 · Send the notice (recorded delivery or by hand)** | **1h** | **T1** |
| **T4 · ⏳ Notice period runs** | **1 month** | **T3** |
| T5 · Book the check-out inspection for H at 14:00 | 30min | T3, T2 |
| T6 · Take out home insurance for the new studio | 1h | — |
| T7 · Send the insurance certificate to the new landlord | 15min | T6 |
| T8 · Agree the key-collection slot (H + 1 / H + 2) with the new landlord | 30min | T5 |
| T9 · Apply for housing aid at the new address | 2h | — |
| T10 · Cancel the current home insurance, effective after H | 30min | T5, T6 |
| T11 · Do the last grocery run, sized for two weeks | 2h | — |
| T12 · ⏳ Eat down the fridge and cupboards | 2 weeks | T11 |
| T13 · Buy ready meals for the last days | 1h | T12 |
| T14 · Collect boxes and bags | 2h | — |
| T15 · Sort everything into the four destinations | 3h | — |
| T16 · Pack books and decorations for the family home | 3h | T14, T15 |
| T17 · Pack the other things not needed in city B for the family home | 3h | T14, T15 |
| T18 · Give away or bin what is not kept | 2h | T15 |
| T19 · Car trip: load, drive to the family home, unload (H − 11) | 4h | T2, T16, T17 |
| T20 · Pack kitchenware and non-essentials for the stopover | 3h | T14, T15, T13 |
| T21 · Train to the stopover via the family home (H − 5) | 4h | T20, T2 |
| T22 · Train back from the stopover (H − 3) | 3h | T21 |
| T23 · Throw out the leftover food | 1h | T12 |
| T24 · Deep clean 1: kitchen and bathroom | 4h | T20, T23 |
| T25 · Deep clean 2: bedroom, floors, windows | 4h | T24, T22 |
| T26 · Pack clothes, fragile things, sheets and toiletries for city B | 3h | T15 |
| T27 · Leave the studio for the family home (last night was H − 2) | 2h | T25, T26 |
| T28 · Final touch-up clean (H morning, with the family) | 1h | T27 |
| **T29 · Check-out inspection and key handover (H, 14:00)** | **2h** | **T4, T5, T28** |
| T30 · Family takes the cleaning kit and last bags home by car | 1h | T29 |
| **T31 · ⏳ Train to city B with the city-B bags** | **4h30** | **T29, T26** |
| **T32 · Collect the new keys and do the check-in inspection** | **1h** | **T31, T7, T8** |
| T33 · ⏳ Deposit refund (one month, two if damage is found) | 1–2 months | T29 |
| T34 · Fetch the stopover things to city B (after the window) | 4h | T32, T21 |

## Critical path

**T1 → T3 → T4 → T29 → T31 → T32**, about one month plus two days.

The longest chain is the **notice**, not the packing. The one-month wait dwarfs everything you work
on, and it starts *before* the three-week window. That is why "give notice" has to be on the plan
even though it looks like a formality.

Inside the window, the chain with the least slack is the **cleaning chain**:
T20 → T21 → T22 → T25 → T27 → T28 → T29. The kitchen leaves at H − 5 and you only get back at
H − 3, so deep clean 2, moving out and the touch-up all have to fit between Sunday evening and
Wednesday 14:00.

## Questions

### Which task can slip by two days without moving the handover?

**T9 · Apply for housing aid.** Nothing in the window depends on it, so it can slip by days or even
weeks. T14 (collect boxes) also has plenty of room: it starts at H − 20 and is only needed for
packing before H − 11.

### Which task moves everything the moment it slips by one hour?

**T3 · Send the notice**, if it goes out on the last possible day. One hour late means the post
office is closed: the landlord receives it a day later, the notice ends a day after H, and you pay
for the extra time. Once H is booked, **T29** behaves the same way: the slot is 14:00 with the
landlord, and a family member has taken that afternoon off.

### Where do two tasks fight over the same person on the same day?

**H − 1, Tuesday: you.** Deep clean 2 (T25, 4h), moving out (T27, 2h) and the last packing for city
B (T26, if it isn't done yet) all land on you between Sunday evening and Tuesday night. You also
have school commitments that may keep you later. Two ways out: do T26 before the long weekend, or
move T25 to Monday.

There is a smaller clash on **H − 5 (Friday)**: the family has to be free for your stop on the way
to the stopover. That holds only because they can free themselves on Fridays (assumption above).
