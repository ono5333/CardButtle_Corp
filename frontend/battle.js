const output = document.getElementById("output");
const loadCardsBtn = document.getElementById("loadCards");

const battleState = {
  turn: 1,
  marketEnv: "interest_rate_up",
  player: {
    cardId: "9984",
    hp: 560,
    maxHp: 560,
    attack: 620,
    defense: 190,
    credit: 140,
    maxCredit: 140,
    resource: 100,
    maxResource: 100,
    speed: 380,
    status: [],
  },
  enemy: {
    cardId: "7203",
    hp: 950,
    maxHp: 950,
    attack: 280,
    defense: 350,
    credit: 580,
    maxCredit: 580,
    resource: 100,
    maxResource: 100,
    speed: 120,
    status: [],
  },
};

async function loadCards() {
  try {
    const res = await fetch("/api/v1/cards");
    const data = await res.json();
    output.textContent = JSON.stringify(data, null, 2);
  } catch (e) {
    output.textContent = String(e);
  }
}

loadCardsBtn?.addEventListener("click", loadCards);
