# Multi-person and same-city extension — research synthesis

**Question.** Does the place-based model support single-day, single-country, same-city, and multi-person travel? What is the smallest sound group extension?

**Research date:** 2026-08-27. Claims below use primary papers or full author manuscripts unless marked otherwise.

## 1. Capability audit

| Capability | Current status | Finding |
|---|---|---|
| Single day | Supported | Set `D_bar = 1`. Cross-day constraints deactivate. A zero-cost home/end base is needed when there is no paid final night. |
| Single country | Supported | Set `|C| = 1`, omit border arcs, and give the country no unmet visa process. |
| Same city | Supported | This is the standard one-base TTDP/TOPTW restriction. Places remain the optimization nodes. |
| Several people on one shared route | Partial | One route can represent the whole party, but the full model currently aggregates the party into one traveler. |
| Per-person preferences and fairness | Missing | The model needs traveler-indexed utility and a group aggregation rule. |
| Per-person citizenship/visa | Missing | Visa requirements are currently global rather than traveler-indexed. |
| Ticket, room, or vehicle capacity for a party | Missing | A one-seat option can currently be selected for a larger party. |
| Split and rejoin | Missing by scope | This requires traveler-indexed routes and synchronization; it is not a small extension. |

**Conclusion.** Multi-day and multi-country are capabilities, not assumptions. The real gap is multi-person semantics, not same-city routing.

## 2. Strongest primary-source findings

| Source | Verified contribution |
|---|---|
| Anagnostopoulos et al., *Tour Recommendation for Groups* (DMKD 2017), DOI `10.1007/s10618-016-0477-7` — full preprint | Each POI has a value for each member. Person `h` receives `V_h(T) = sum_{i in T} v[h,i]`. The paper studies total, least-misery, and fairness objectives; its fairness form is average satisfaction minus a weighted standard deviation. |
| Amer-Yahia et al., *GroupTravel* (EDBT 2019), DOI `10.5441/002/edbt.2019.13` — full text | Builds city travel packages from individual profiles. It explicitly defines average preference, least misery, pairwise disagreement, and disagreement variance. This directly supports group planning in one city. |
| Masthoff, *Group Modeling* (UMUAI 2004), DOI `10.1023/B:USER.0000010138.79319.fd` — full author preprint | Human subjects used average, average-without-misery, least-misery, and fairness strategies. The study also shows why individual scores should be normalized before aggregation. |
| Nagata et al., *A Method to Plan Group Tours with Joining and Forking* (SEAL 2006), DOI `10.1007/11903697_111` — full author manuscript | Gives each member an individual route, preference, start/end location, speed, and time restriction. Members may travel alone, join at a place, wait, move together, and split again. This confirms that split/rejoin requires per-member route and time state. |
| Stiglic et al., *The Benefits of Meeting Points in Ride-sharing Systems* (TR-B 2015), DOI `10.1016/j.trb.2015.07.025` — full working paper | Formalizes an individual leg to a meeting point, a shared leg, capacity, and time-window intersection. This is a transferable synchronization pattern for optional rendezvous. |
| Lim et al., *PersTour* (IJCAI 2015), open proceedings `ijcai.org/Abstract/15/253` — full text | Uses person-specific POI interest and visit duration inside an orienteering model. This supports traveler-indexed utility and duration rather than one average user. |

## 3. Recommended group scope

The thesis should first support a **shared-party itinerary**:

- `H = {1,...,N}` is the traveler set.
- Every traveler follows the same selected route `x[i,j,d,m]` and day assignment `z[i,d]`.
- Each traveler has individual preferences, fatigue limits, accessibility requirements, citizenship, and visa state.
- Split/rejoin remains an explicitly named future extension.

This closes the important group gaps without multiplying the dominant routing variables by `N`.

## 4. Minimal mathematical extension

### 4.1 Individual and group utility

For traveler `h`, define normalized satisfaction:

`V[h] = (sum over i,d of v[h,i] * z[i,d]) / R[h]`, with `R[h] > 0`.

Let `mu_H` represent the least-satisfied member:

`mu_H <= V[h]` for every `h in H`.

A simple group objective is:

`maximize sum over h of omega[h] * V[h] + lambda_H * mu_H`.

The first term rewards total group satisfaction. `mu_H` prevents one member from being consistently ignored. A disagreement penalty can be tested as an alternative, not assumed as the only correct rule.

### 4.2 Capacity

Let `cap[i,d]` be the available number of tickets, seats, appointment slots, or beds relevant to assignment `(i,d)`.

For a shared party:

`N * z[i,d] <= cap[i,d]`.

The instance builder may remove `(i,d)` before solving when `cap[i,d] < N`.

### 4.3 Shared and per-person costs

Each cost item needs a type:

- per-person: entrance ticket, individual transit fare;
- shared: taxi, private vehicle, room bundle;
- quantity-based: number of rooms or vehicles required.

For mode `m`, let `flat[m] = 1` mean one shared charge. Then the effective travel cost is:

`groupCost[i,j,d,m] = c[i,j,d,m]` when `flat[m] = 1`, otherwise `N * c[i,j,d,m]`.

Lodging cost is the cheapest valid room plan for `N` travelers, supplied as instance data.

### 4.4 Per-person hard constraints

For every traveler `h`:

- accessibility: `z[i,d] <= accessible[h,i]`;
- fatigue: `sum_i phi[h,i] * z[i,d] + travelFatigue[h,d] <= fatigueLimit[h,d]`;
- visa: if the group is present in country `c` on day `d`, every process in `Req[h,c]` must be issued before `d`.

The shared route remains feasible only when it is feasible for every member.

### 4.5 Split/rejoin extension

Split/rejoin would require at least:

- `z[h,i,d]` and `x[h,i,j,d,m]`;
- person-specific arrival and service times;
- join variables or equal-time constraints at rendezvous nodes;
- shared-capacity and shared-cost linking across travelers.

This multiplies routing binaries by `N`, so it should not be presented as part of the minimal thesis model.

## 5. Solver implications

The shared-party extension adds mostly data and `O(N)` utility, visa, capacity, and fatigue constraints. The route variables remain unchanged, so the current mathematical formulation and possible MILP, CP-SAT, ALNS, or hybrid approaches remain applicable.

The split/rejoin version changes the problem substantially. It should be evaluated separately only if the shared-party model is completed early.

## 6. Recommended proposal wording

> The model supports one traveler or a group traveling on a shared itinerary. Multi-day and multi-country travel are optional capabilities; a single-day trip in one city is a direct restriction of the same place-based model. Group members may have different preferences, accessibility requirements, fatigue limits, citizenships, and visa conditions. Splitting and rejoining are reserved as a later extension because they require separate routes and synchronization for each traveler.
