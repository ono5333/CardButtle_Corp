package handlers

import (
	"math"
	"net/http"

	"marketlegends/models"

	"github.com/gin-gonic/gin"
)

type startBattleRequest struct {
	PlayerCardID string `json:"player_card_id"`
	EnemyCardID  string `json:"enemy_card_id"`
}

type actionRequest struct {
	BattleID   string `json:"battle_id"`
	Action     string `json:"action"`
	StrategyID string `json:"strategy_id"`
}

func StartBattle(c *gin.Context) {
	var req startBattleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "invalid request"}})
		return
	}

	cardsMu.RLock()
	playerCard, ok1 := cards[req.PlayerCardID]
	enemyCard, ok2 := cards[req.EnemyCardID]
	cardsMu.RUnlock()
	if !ok1 || !ok2 {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": gin.H{"code": "CARD_NOT_FOUND", "message": "card not found"}})
		return
	}

	player := cardToCombatant(playerCard)
	enemy := cardToCombatant(enemyCard)
	init := "player_first"
	if enemy.Speed > player.Speed {
		init = "enemy_first"
	}

	session := models.BattleSession{
		BattleID:    newBattleID(),
		Turn:        1,
		Status:      "in_progress",
		Initiative:  init,
		MarketEnvID: "interest_rate_up",
		Player:      player,
		Enemy:       enemy,
		Log:         []string{"battle started"},
	}

	battlesMu.Lock()
	battles[session.BattleID] = session
	battlesMu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"battle_id":             session.BattleID,
			"turn":                  session.Turn,
			"initiative":            session.Initiative,
			"market_env":            gin.H{"id": "interest_rate_up", "label": "Interest Rate Up"},
			"player":                session.Player,
			"enemy":                 session.Enemy,
			"log":                   session.Log,
			"available_actions":     []string{"attack", "defend", "invest"},
			"available_strategies":  availableStrategies(playerCard, session.Player, session.Enemy),
			"battle_result":         nil,
			"credit_recovery_ratio": 0.10,
		},
	})
}

func BattleAction(c *gin.Context) {
	var req actionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "invalid request"}})
		return
	}

	battlesMu.Lock()
	session, ok := battles[req.BattleID]
	if !ok {
		battlesMu.Unlock()
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": gin.H{"code": "BATTLE_NOT_FOUND", "message": "battle not found"}})
		return
	}
	if session.Status != "in_progress" {
		battlesMu.Unlock()
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "BATTLE_ALREADY_ENDED", "message": "battle already ended"}})
		return
	}

	applyTurnStart(&session)

	switch req.Action {
	case "attack":
		if session.Player.Resource < 40 {
			battlesMu.Unlock()
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "resource not enough"}})
			return
		}
		session.Player.Resource -= 40
		dmg := calcAttackDamage(session.Player.Attack, session.Enemy.Defense, 1.0, 1.0)
		session.Enemy.HP = maxInt(0, session.Enemy.HP-dmg)
		session.Log = append(session.Log, "player attack")

	case "defend":
		if session.Player.Credit < 30 {
			battlesMu.Unlock()
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "credit not enough"}})
			return
		}
		session.Player.Credit -= 30
		heal := int(math.Floor(float64(session.Player.MaxHP) * 0.15))
		session.Player.HP = minInt(session.Player.MaxHP, session.Player.HP+heal)
		session.Player.Status = append(session.Player.Status, models.StatusEffect{Type: "defense_up", Value: 1.3, RemainingTurns: 2})
		session.Log = append(session.Log, "player defend")

	case "invest":
		if session.Player.Resource < 20 {
			battlesMu.Unlock()
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "resource not enough"}})
			return
		}
		session.Player.Resource -= 20
		session.Player.Status = append(session.Player.Status, models.StatusEffect{Type: "attack_up", Value: 1.5, RemainingTurns: 2})
		session.Log = append(session.Log, "player invest")

	case "strategy":
		cardsMu.RLock()
		playerCard := cards[session.Player.CardID]
		cardsMu.RUnlock()
		if !hasSkill(playerCard, req.StrategyID) {
			battlesMu.Unlock()
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "strategy not available"}})
			return
		}
		switch req.StrategyID {
		case "ma":
			if session.Player.Credit <= 0 || playerCard.Financial.MarketCap <= cards[session.Enemy.CardID].Financial.MarketCap {
				battlesMu.Unlock()
				c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "ma precondition failed"}})
				return
			}
			stolen := session.Enemy.Credit
			session.Player.Credit = 0
			session.Enemy.Credit = 0
			mega := int(math.Floor(float64(stolen) * 2.5))
			session.Enemy.HP = maxInt(0, session.Enemy.HP-mega)
			session.Log = append(session.Log, "player ma")
		case "new_business":
			if session.Player.Resource < 30 {
				battlesMu.Unlock()
				c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "resource not enough"}})
				return
			}
			session.Player.Resource -= 30
			dmg := int(math.Floor(float64(session.Player.Attack) * 2.0))
			session.Enemy.HP = maxInt(0, session.Enemy.HP-dmg)
			session.Log = append(session.Log, "player new_business")
		default:
			battlesMu.Unlock()
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "unsupported strategy"}})
			return
		}
	default:
		battlesMu.Unlock()
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": gin.H{"code": "INVALID_ACTION", "message": "unknown action"}})
		return
	}

	if session.Enemy.HP <= 0 {
		session.Status = "win"
		session.Result = &models.BattleResult{Winner: "player", Reason: "enemy_hp_zero"}
	} else if session.Player.HP <= 0 {
		session.Status = "lose"
		session.Result = &models.BattleResult{Winner: "enemy", Reason: "player_hp_zero"}
	} else {
		session.Turn++
	}

	battles[session.BattleID] = session
	battlesMu.Unlock()

	cardsMu.RLock()
	playerCard := cards[session.Player.CardID]
	cardsMu.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"battle_id":            session.BattleID,
			"turn":                 session.Turn,
			"initiative":           session.Initiative,
			"market_env":           gin.H{"id": "interest_rate_up", "label": "Interest Rate Up"},
			"player":               session.Player,
			"enemy":                session.Enemy,
			"log":                  session.Log,
			"available_actions":    []string{"attack", "defend", "invest"},
			"available_strategies": availableStrategies(playerCard, session.Player, session.Enemy),
			"battle_result":        session.Result,
		},
	})
}

func GetBattle(c *gin.Context) {
	id := c.Param("id")
	battlesMu.RLock()
	session, ok := battles[id]
	battlesMu.RUnlock()
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": gin.H{"code": "BATTLE_NOT_FOUND", "message": "battle not found"}})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"battle_id":  session.BattleID,
			"turn":       session.Turn,
			"status":     session.Status,
			"initiative": session.Initiative,
			"player":     session.Player,
			"enemy":      session.Enemy,
			"log":        session.Log,
		},
	})
}

func cardToCombatant(card models.Card) models.Combatant {
	return models.Combatant{
		CardID:      card.ID,
		Name:        card.Name,
		Icon:        card.Icon,
		HP:          card.Params.HP,
		MaxHP:       card.Params.HP,
		Attack:      card.Params.Attack,
		Defense:     card.Params.Defense,
		Credit:      card.Params.Credit,
		MaxCredit:   card.Params.Credit,
		Resource:    100,
		MaxResource: 100,
		Speed:       card.Params.Speed,
		Status:      []models.StatusEffect{},
	}
}

func applyTurnStart(s *models.BattleSession) {
	// interest_rate_up penalty
	cardsMu.RLock()
	playerCard := cards[s.Player.CardID]
	cardsMu.RUnlock()
	if playerCard.Financial.DebtRatio > 0.5 {
		dmg := int(math.Floor(float64(s.Player.MaxHP) * 0.05))
		s.Player.HP = maxInt(0, s.Player.HP-dmg)
	}
	// recovery
	s.Player.Resource = minInt(s.Player.MaxResource, s.Player.Resource+int(math.Floor(float64(s.Player.MaxResource)*0.2)))
	s.Player.Credit = minInt(s.Player.MaxCredit, s.Player.Credit+int(math.Floor(float64(s.Player.MaxCredit)*0.1)))
}

func calcAttackDamage(attack int, defense int, statusAtk float64, statusDef float64) int {
	base := int(math.Floor(float64(attack) * statusAtk))
	defVal := int(math.Floor(float64(defense) * statusDef))
	net := maxInt(0, base-defVal)
	return int(math.Floor(float64(net) * 1.0))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
