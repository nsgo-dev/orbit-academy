package sim

import "testing"

// offerOf returns p's first offer waiting, failing without one.
func offerOf(t *testing.T, p *player) Offer {
	t.Helper()
	if p.NumOffers == 0 {
		t.Fatal("no offer waiting")
	}
	return p.Offers[0]
}

// takeable reports why card c of an offer is not one p could take, or "" when it is.
func takeable(d *Data, p *player, c OfferCard) string {
	switch c.Kind {
	case OfferWeapon:
		if p.Level(c.Weapon) != 0 || p.NumWeapons >= d.Player.MaxWeapons {
			return "a weapon kind owned or without a free slot"
		}
	case OfferLevel:
		if l := p.Level(c.Weapon); l == 0 || l >= MaxLevel {
			return "a level for a weapon not owned or at its most"
		}
	case OfferBoost:
		b, ok := c.Pickup.Boost()
		if !ok || p.Boosts[b] >= d.Pickups.Boosts.Boost(b).Max {
			return "a boost at its most or not a boost"
		}
	case OfferPassive:
		k, ok := c.Pickup.Passive()
		if !ok || p.Passives[k] >= d.Pickups.Passives.Passive(k).Max {
			return "a passive at its most or not a passive"
		}
	case OfferEvolve:
		for _, ws := range p.WeaponList() {
			if ws.Kind == c.Weapon && d.CanEvolve(&p.PlayerState, ws) {
				return ""
			}
		}
		return "an evolution of a weapon that may not evolve"
	default:
		return "a heal card while something else was left"
	}
	return ""
}

// A chest gives an offer of three different cards the player can all take, announced with EventOffer, and changes nothing else until a card is chosen.
func TestChestOffersThreeCards(t *testing.T) {
	d := quietData(t)
	var seen [OfferHeal + 1]int
	for seed := uint64(1); seed <= 200; seed++ {
		w := newWorld(t, d, seed, false)
		p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 2}, WeaponState{Kind: WeaponZap, Level: MaxLevel})
		p.Boosts[BoostCount] = d.Pickups.Boosts.Count.Max
		p.Passives[PassiveRegen] = 1
		before := p.PlayerState
		w.applyPickup(p, &PickupState{Kind: PickupBox})
		o := offerOf(t, p)
		if o.NumCards != OfferCards || p.NumOffers != 1 {
			t.Fatalf("seed %d: %d cards, %d offers; want %d cards in one offer", seed, o.NumCards, p.NumOffers, OfferCards)
		}
		for i, c := range o.CardList() {
			if why := takeable(d, p, c); why != "" {
				t.Fatalf("seed %d: card %d %+v is %s", seed, i+1, c, why)
			}
			for _, e := range o.Cards[:i] {
				if e == c {
					t.Fatalf("seed %d: card %+v twice in %+v", seed, c, o)
				}
			}
			seen[c.Kind]++
		}
		if countEvents(w, EventOffer, func(e Event) bool { return e.Source == p.ID && e.Level == 1 }) != 1 {
			t.Fatalf("seed %d: no offer event", seed)
		}
		after := p.PlayerState
		after.Offers, after.NumOffers = before.Offers, before.NumOffers
		if after != before {
			t.Fatalf("seed %d: the chest changed the player before a choice", seed)
		}
	}
	for k := OfferWeapon; k < OfferHeal; k++ {
		if seen[k] == 0 {
			t.Errorf("no card of kind %d in 200 offers: %v", k, seen)
		}
	}
	if seen[OfferHeal] != 0 {
		t.Errorf("%d heal cards while plenty was left", seen[OfferHeal])
	}
}

// Input.Choice takes a card of the first offer waiting as the step begins: a new weapon kind joins at level 1, a level raises its weapon, a boost or passive adds a stack.
func TestChoiceAppliesCard(t *testing.T) {
	d := quietData(t)
	for _, tc := range []struct {
		card  OfferCard
		check func(p *player) bool
	}{
		{OfferCard{Kind: OfferWeapon, Weapon: WeaponLolly}, func(p *player) bool { return p.Level(WeaponLolly) == 1 && p.NumWeapons == 2 }},
		{OfferCard{Kind: OfferLevel, Weapon: WeaponStar}, func(p *player) bool { return p.Level(WeaponStar) == 4 }},
		{OfferCard{Kind: OfferBoost, Pickup: PickupHaste}, func(p *player) bool { return p.Boosts[BoostSpeed] == 1 }},
		{OfferCard{Kind: OfferPassive, Pickup: PickupGuard}, func(p *player) bool { return p.Passives[PassiveGuard] == 1 }},
		{OfferCard{Kind: OfferHeal}, func(p *player) bool { return p.HP == 50+d.Pickups.Offers.Heal }},
	} {
		w := newWorld(t, d, 3, false)
		p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 3})
		p.HP = 50
		p.Offers[0] = Offer{NumCards: 3, Cards: [OfferCards]OfferCard{{Kind: OfferHeal}, tc.card, {Kind: OfferPassive, Pickup: PickupVigor}}}
		p.NumOffers = 1
		id := p.ID
		// A choice past the cards, or none, leaves the offer waiting.
		for _, c := range []int{0, 4, -1} {
			w.Step([]PlayerInput{{Player: id, Input: Input{Choice: c}}})
			if q := w.playerByID(id); q.NumOffers != 1 || q.HP != 50 {
				t.Fatalf("choice %d took a card: %d offers, HP %v", c, q.NumOffers, q.HP)
			}
		}
		w.Step([]PlayerInput{{Player: id, Input: Input{Choice: 2}}})
		q := w.playerByID(id)
		if !tc.check(q) || q.NumOffers != 0 || q.Passives[PassiveVigor] != 0 {
			t.Fatalf("card %+v: %+v", tc.card, q.PlayerState)
		}
		// With no offer waiting a choice does nothing.
		w.Step([]PlayerInput{{Player: id, Input: Input{Choice: 1}}})
		if q := w.playerByID(id); q.NumOffers != 0 || !tc.check(q) {
			t.Fatalf("a choice without an offer changed the player: %+v", q.PlayerState)
		}
	}
}

// A player holding everything at its most gets a heal card alone; one with a weapon kind still to find but no free slot gets no weapon card.
func TestOfferWhenAlmostMaxed(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 1, false)
	var all []WeaponState
	for k := WeaponKind(0); k < NumWeaponKinds; k++ {
		all = append(all, evolved(k))
	}
	p := addAt(t, w, Vec{}, false, all...)
	for b := BoostKind(0); b < NumBoostKinds; b++ {
		p.Boosts[b] = d.Pickups.Boosts.Boost(b).Max
	}
	for k := PassiveKind(0); k < NumPassiveKinds; k++ {
		p.Passives[k] = d.Pickups.Passives.Passive(k).Max
	}
	w.offer(p)
	if o := offerOf(t, p); o.NumCards != 1 || o.Cards[0].Kind != OfferHeal {
		t.Fatalf("everything at its most: %+v, want a heal card alone", o)
	}

	d1 := quietData(t)
	d1.Player.MaxWeapons = 1
	if err := d1.Validate(); err != nil {
		t.Fatal(err)
	}
	for seed := uint64(1); seed <= 50; seed++ {
		w1 := newWorld(t, d1, seed, false)
		q := addAt(t, w1, Vec{}, false, WeaponState{Kind: WeaponBubble, Level: 2})
		w1.offer(q)
		o := offerOf(t, q)
		for _, c := range o.CardList() {
			if why := takeable(d1, q, c); why != "" {
				t.Fatalf("seed %d: card %+v is %s", seed, c, why)
			}
		}
	}
}

// Offers queue: the first waiting is the one a choice takes, and a player with MaxOffers waiting leaves the next chest on the ground until it chooses.
func TestOffersQueue(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 9, false)
	p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 1})
	id := p.ID
	for range MaxOffers {
		w.offer(p)
	}
	first, second := p.Offers[0], p.Offers[1]
	w.dropPickup(PickupBox, 0, 1, Vec{})
	steps(w, 60, PlayerInput{Player: id})
	p = w.playerByID(id)
	if p.NumOffers != MaxOffers || w.View().PickupCount() != 1 {
		t.Fatalf("a full queue took the chest: %d offers, %d pickups lying", p.NumOffers, w.View().PickupCount())
	}
	w.Step([]PlayerInput{{Player: id, Input: Input{Choice: 1}}})
	p = w.playerByID(id)
	if p.Offers[0] != second {
		t.Fatalf("the choice did not take the first offer %+v", first)
	}
	if p.NumOffers != MaxOffers || w.View().PickupCount() != 0 {
		t.Fatalf("after a choice the chest should be taken into the queue: %d offers, %d pickups lying", p.NumOffers, w.View().PickupCount())
	}
}

// The same seed and the same choices give the same world; another choice gives another.
func TestChoicesAreDeterministic(t *testing.T) {
	d := quietData(t)
	run := func(choice int) uint64 {
		w := newWorld(t, d, 21, false)
		p := addAt(t, w, Vec{}, false, WeaponState{Kind: WeaponStar, Level: 2})
		id := p.ID
		for range 3 {
			w.dropPickup(PickupBox, 0, 1, Vec{})
		}
		steps(w, 40, PlayerInput{Player: id})
		for range 3 {
			w.Step([]PlayerInput{{Player: id, Input: Input{Choice: choice}}})
			w.Step([]PlayerInput{{Player: id}})
		}
		if q := w.playerByID(id); q.NumOffers != 0 {
			t.Fatalf("%d offers left after three choices", q.NumOffers)
		}
		return w.Checksum()
	}
	if run(1) != run(1) || run(3) != run(3) {
		t.Fatal("the same choices gave different worlds")
	}
	if run(1) == run(3) {
		t.Fatal("other choices gave the same world")
	}
}

// A fallen player's offers go with it.
func TestOffersClearOnDeath(t *testing.T) {
	d := quietData(t)
	w := newWorld(t, d, 4, false)
	p := addAt(t, w, Vec{}, false)
	w.offer(p)
	w.hitPlayer(w.playerIndex(p.ID), 1e6, nil, WeaponStar, 0, false, Vec{}, 0)
	if q := w.playerByID(p.ID); q.Alive || q.NumOffers != 0 {
		t.Fatalf("fallen player kept %d offers", q.NumOffers)
	}
}

// TestRecommendedCard checks the card a player who does not choose is given: an evolution first, then a new weapon kind before a boost, the catalyst a weapon at level 6 or above still lacks before the other boosts and passives, a boost before a level, a level before a passive item, the heal card first only below half health, the first card on a tie, and none without an offer.
func TestRecommendedCard(t *testing.T) {
	d := DefaultData()
	weapon := OfferCard{Kind: OfferWeapon, Weapon: WeaponBubble}
	boost := OfferCard{Kind: OfferBoost, Pickup: PickupMight}
	level := OfferCard{Kind: OfferLevel, Weapon: WeaponStar}
	passive := OfferCard{Kind: OfferPassive, Pickup: PickupGuard}
	heal := OfferCard{Kind: OfferHeal}
	evolve := OfferCard{Kind: OfferEvolve, Weapon: WeaponStar}
	// The star's catalyst is swift.
	swift := OfferCard{Kind: OfferPassive, Pickup: PickupSwift}
	for _, tc := range []struct {
		name  string
		hp    float64
		star  int
		cards []OfferCard
		want  int
	}{
		{"weapon first", 100, 1, []OfferCard{passive, level, weapon}, 3},
		{"boost before level", 100, 1, []OfferCard{level, passive, boost}, 3},
		{"level before passive", 100, 1, []OfferCard{passive, level}, 2},
		{"heal last when healthy", 100, 1, []OfferCard{heal, passive}, 2},
		{"heal at half health still last", 50, 1, []OfferCard{passive, heal}, 1},
		{"heal first when hurt", 49, 1, []OfferCard{weapon, boost, heal}, 3},
		{"first on a tie", 100, 1, []OfferCard{level, OfferCard{Kind: OfferLevel, Weapon: WeaponZap}}, 1},
		{"evolve before a weapon", 100, MaxLevel, []OfferCard{weapon, evolve, boost}, 2},
		{"catalyst before a boost", 100, 6, []OfferCard{boost, swift, level}, 2},
		{"catalyst after a weapon", 100, 7, []OfferCard{swift, weapon}, 2},
		{"catalyst of a low weapon is a passive", 100, 5, []OfferCard{swift, boost}, 2},
		{"heal before evolve when hurt", 40, MaxLevel, []OfferCard{evolve, heal}, 2},
	} {
		p := PlayerState{HP: tc.hp, MaxHP: 100, NumOffers: 1, NumWeapons: 1}
		p.Weapons[0] = WeaponState{Kind: WeaponStar, Level: tc.star}
		p.Offers[0].NumCards = copy(p.Offers[0].Cards[:], tc.cards)
		if got := RecommendedCard(d, p); got != tc.want {
			t.Errorf("%s: recommended card %d, want %d", tc.name, got, tc.want)
		}
	}
	if got := RecommendedCard(d, PlayerState{HP: 10, MaxHP: 100}); got != 0 {
		t.Errorf("recommended card %d without an offer", got)
	}
}
