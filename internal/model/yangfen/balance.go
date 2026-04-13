// 余额数据模型
// 提供用户氧分余额的查询、更新和清除功能
package yangfen

import (
	"time"
)

type Balance struct {
	Uid       string `json:"uid"`
	Balance   int    `json:"balance"`
	ExpireAt  int64  `json:"expire_at"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

func GetBalance(uid string) (int, error) {
	Lock()
	defer Unlock()

	var balance int
	var expireAt int64
	err := db.QueryRow(`
		SELECT balance, expire_at FROM yangfen_db_balance WHERE uid = ?
	`, uid).Scan(&balance, &expireAt)

	if err != nil {
		return 0, nil
	}

	now := time.Now().Unix()
	if expireAt > 0 && now > expireAt {
		balance = 0
		_, _ = db.Exec(`
			UPDATE yangfen_db_balance 
			SET balance = 0, expire_at = 0, updated_at = ? 
			WHERE uid = ?
		`, now, uid)
	}

	return balance, nil
}

func GetBalanceWithExpire(uid string) (*Balance, error) {
	Lock()
	defer Unlock()

	var b Balance
	err := db.QueryRow(`
		SELECT uid, balance, expire_at, created_at, updated_at 
		FROM yangfen_db_balance WHERE uid = ?
	`, uid).Scan(&b.Uid, &b.Balance, &b.ExpireAt, &b.CreatedAt, &b.UpdatedAt)

	if err != nil {
		return &Balance{Uid: uid, Balance: 0, ExpireAt: 0}, nil
	}

	now := time.Now().Unix()
	if b.ExpireAt > 0 && now > b.ExpireAt {
		b.Balance = 0
		b.ExpireAt = 0
		b.UpdatedAt = now
		_, _ = db.Exec(`
			UPDATE yangfen_db_balance 
			SET balance = 0, expire_at = 0, updated_at = ? 
			WHERE uid = ?
		`, now, uid)
	}

	return &b, nil
}

func UpdateBalance(uid string, amount int, expireAt int64) error {
	Lock()
	defer Unlock()

	now := time.Now().Unix()

	result, err := db.Exec(`
		UPDATE yangfen_db_balance 
		SET balance = ?, expire_at = ?, updated_at = ? 
		WHERE uid = ?
	`, amount, expireAt, now, uid)

	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		_, err = db.Exec(`
			INSERT INTO yangfen_db_balance (uid, balance, expire_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)
		`, uid, amount, expireAt, now, now)
	}

	return err
}

func ClearBalance(uid string) error {
	Lock()
	defer Unlock()

	_, err := db.Exec(`DELETE FROM yangfen_db_balance WHERE uid = ?`, uid)
	return err
}
