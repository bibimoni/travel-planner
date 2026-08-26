# Thesis Proposal — Short Technical Summary

## 1. Optimization problem

Given travelers, candidate places, trip dates, transport links, costs, time windows, and preferences, compute `K ≥ 1` feasible and diverse itineraries maximizing group satisfaction.

The model is **place-based**: a node is a POI, lodging, station, airport, border point, embassy, or visa center. A city or country is metadata over places, not the optimization unit.

Multi-day and multi-country travel are capabilities, not assumptions. A same-city day trip is the special case `D = 1` and `|C| = 1`.

## 2. Mathematical input

An instance is

`I = (H, P, C, D, M, E, W, Pred, Mand, Exc, θ, G, {B_d}, S, K, D_min)`,

where:

- `H` is the set of travelers;
- `P = O ∪ B ∪ T ∪ F` is the set of places: POIs, lodging bases, transport nodes, and service facilities;
- `C` is the set of countries and `γ(i)` is the country containing place `i`;
- `D = {1,…,D̄}` is the set of trip days;
- `M` and `E^{d,m}` are transport modes and usable day/mode arcs;
- `W_i^d` contains opening or appointment windows;
- `Pred`, `Mand`, and `Exc` contain precedence, mandatory-place, and incompatibility rules;
- `θ_h` is traveler `h`'s preference vector and `v_hi(θ_h)` is their value for place `i`;
- `G` is the money budget and `B_d` is day `d`'s time budget;
- `S` contains travel-time, processing, or visa-outcome scenarios;
- `K` is the number of alternatives and `D_min` is their minimum diversity.

Travel arcs have departure-dependent time `t_ij^m(τ)` and cost `c_ij^m(τ)`. Places have visit durations, fees, fatigue costs, accessibility rules, and service windows.

## 3. Decision variables and output

The main variables are:

- `y_i ∈ {0,1}`: visit place `i`;
- `z_id ∈ {0,1}`: assign place `i` to day `d`;
- `x_ij^{dm} ∈ {0,1}`: travel from `i` to `j` by mode `m` on day `d`;
- `a_id, s_id, q_id`: arrival, service-start, and visit duration;
- `u_bd ∈ {0,1}`: sleep at lodging `b` after day `d`;
- `η_hc^d ∈ {0,1}`: traveler `h` is present in country `c` on day `d`.

The output is a set

`Π = {π¹,…,πᴷ}`,

where every itinerary `πᵏ = (y,z,x,a,s,q,u,η)` satisfies all hard constraints and every pair obeys

`JaccardDistance({(i,d): z_idᵃ=1}, {(i,d): z_idᵇ=1}) ≥ D_min`.

The baseline group mode uses one shared route for all travelers. Person-specific split-and-rejoin routes require traveler-indexed `x_hij^{dm}` and are an optional extension, not silently assumed.

## 4. Objective

For traveler `h`, define normalized itinerary satisfaction

`V_h = (Σ_i,d v_hi(θ_h) z_id) / R_h`,

where `R_h > 0` normalizes different preference scales. Let `U_d` be group utility on day `d`, `μ_D` the minimum utility over used days, and `μ_H ≤ V_h` for every traveler.

The proposed lexicographic objective is:

1. **L0:** satisfy all hard constraints;
2. **L1:** maximize `Σ_h ω_h V_h + λ_D μ_D + λ_H μ_H`;
3. **L2:** minimize money, travel time, and fatigue.

`μ_D` prevents one poor trip day. `μ_H` prevents one group member from receiving consistently poor recommendations. Hard feasibility is never exchanged for utility.

## 5. Required capabilities

A feasible itinerary enforces:

1. place-level routing for one or more travelers;
2. single-day, multi-day, same-city, or multi-country instances;
3. individual preferences with group utility and fairness;
4. opening hours, appointments, visit durations, precedence, and waiting;
5. departure-time-dependent transport and scheduled overnight legs;
6. daily time, total money, fatigue, accessibility, and pace limits;
7. nightly lodging and continuity between consecutive days;
8. visa application, processing delay, issuance, and country-entry state;
9. mandatory places, incompatible choices, and optional activities;
10. robust deadline checks and scenario-based replanning;
11. `K` diverse alternatives with explanations for differences or infeasibility.

## 6. Candidate solution methods

The mathematical model is solver-independent. The thesis will compare MILP, CP-SAT, ALNS, and hybrid variants. One candidate is **hybrid ALNS + CP-SAT**:

- CP-SAT or MILP handles assignment, hard constraints, small exact cases, and bounds;
- ALNS performs the main scalable search by destroying and repairing itinerary segments;
- CP-SAT exactly repairs selected ALNS neighborhoods;
- small dynamic programs handle inter-region sequencing when useful.

The final method will be selected experimentally using feasibility, solution quality, optimality gap, and runtime.

**Current scope:** shared group itinerary. The ongoing research extension will formalize optional split/rejoin routing and synchronize meetings without weakening the shared-route core.
