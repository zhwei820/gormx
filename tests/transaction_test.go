package tests_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	. "gorm.io/gorm/utils/tests"
)

func TestTransaction(t *testing.T) {
	tx := DB.Begin()
	user := *GetUser("transaction", Config{})

	if err := gorm.G[User](tx).Save(context.Background(), &user); err != nil {
		t.Fatalf("No error should raise, but got %v", err)
	}

	if err := txFirstUserByName(tx, "transaction"); err != nil {
		t.Fatalf("Should find saved record, but got %v", err)
	}

	user1 := *GetUser("transaction1-1", Config{})

	if err := gorm.G[User](tx).Save(context.Background(), &user1); err != nil {
		t.Fatalf("No error should raise, but got %v", err)
	}

	if err := txFirstUserByName(tx, user1.Name); err != nil {
		t.Fatalf("Should find saved record, but got %v", err)
	}

	if sqlTx, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok || sqlTx == nil {
		t.Fatalf("Should return the underlying sql.Tx")
	}

	tx.Rollback()

	if err := txFirstUserByName(DB, "transaction"); err == nil {
		t.Fatalf("Should not find record after rollback, but got %v", err)
	}

	txDB := DB.Clauses(clause.Where{Exprs: []clause.Expression{clause.Eq{Column: "fake_name", Value: "fake_name"}}})
	tx2 := txDB.Session(&gorm.Session{NewDB: true}).Begin()
	user2 := *GetUser("transaction-2", Config{})
	if err := gorm.G[User](tx2).Save(context.Background(), &user2); err != nil {
		t.Fatalf("No error should raise, but got %v", err)
	}

	if err := txFirstUserByName(tx2, "transaction-2"); err != nil {
		t.Fatalf("Should find saved record, but got %v", err)
	}

	tx2.Commit()

	if err := txFirstUserByName(DB, "transaction-2"); err != nil {
		t.Fatalf("Should be able to find committed record, but got %v", err)
	}

	t.Run("this is test nested transaction and prepareStmt coexist case", func(t *testing.T) {
		// enable prepare statement
		tx3 := DB.Session(&gorm.Session{PrepareStmt: true})
		if err := tx3.Transaction(func(tx4 *gorm.DB) error {
			// nested transaction
			return tx4.Transaction(func(tx5 *gorm.DB) error {
				return txFirstUserByName(tx5, "transaction-2")
			})
		}); err != nil {
			t.Fatalf("prepare statement and nested transaction coexist: %v", err)
		}
	})
}

func TestCancelTransaction(t *testing.T) {
	ctx := context.Background()
	ctx, cancelFunc := context.WithCancel(ctx)
	cancelFunc()

	user := *GetUser("cancel_transaction", Config{})
	gorm.G[User](DB).Create(context.Background(), &user)

	err := DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		gorm.G[User](tx).Where(gorm.PK[User](user.ID)).First(ctx)
		return nil
	})

	if err == nil {
		t.Fatalf("Transaction should get error when using cancelled context")
	}
}

func TestTransactionWithBlock(t *testing.T) {
	assertPanic := func(f func()) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("The code did not panic")
			}
		}()
		f()
	}

	// rollback
	err := DB.Transaction(func(tx *gorm.DB) error {
		user := *GetUser("transaction-block", Config{})
		if err := gorm.G[User](tx).Save(context.Background(), &user); err != nil {
			t.Fatalf("No error should raise")
		}

		if err := txFirstUserByName(tx, user.Name); err != nil {
			t.Fatalf("Should find saved record")
		}

		return errors.New("the error message")
	})

	if err != nil && err.Error() != "the error message" {
		t.Fatalf("Transaction return error will equal the block returns error")
	}

	if err := txFirstUserByName(DB, "transaction-block"); err == nil {
		t.Fatalf("Should not find record after rollback")
	}

	// commit
	DB.Transaction(func(tx *gorm.DB) error {
		user := *GetUser("transaction-block-2", Config{})
		if err := gorm.G[User](tx).Save(context.Background(), &user); err != nil {
			t.Fatalf("No error should raise")
		}

		if err := txFirstUserByName(tx, user.Name); err != nil {
			t.Fatalf("Should find saved record")
		}
		return nil
	})

	if err := txFirstUserByName(DB, "transaction-block-2"); err != nil {
		t.Fatalf("Should be able to find committed record")
	}

	// panic will rollback
	assertPanic(func() {
		DB.Transaction(func(tx *gorm.DB) error {
			user := *GetUser("transaction-block-3", Config{})
			if err := gorm.G[User](tx).Save(context.Background(), &user); err != nil {
				t.Fatalf("No error should raise")
			}

			if err := txFirstUserByName(tx, user.Name); err != nil {
				t.Fatalf("Should find saved record")
			}

			panic("force panic")
		})
	})

	if err := txFirstUserByName(DB, "transaction-block-3"); err == nil {
		t.Fatalf("Should not find record after panic rollback")
	}
}

func TestTransactionRaiseErrorOnRollbackAfterCommit(t *testing.T) {
	tx := DB.Begin()
	user := User{Name: "transaction"}
	if err := gorm.G[User](tx).Save(context.Background(), &user); err != nil {
		t.Fatalf("No error should raise")
	}

	if err := tx.Commit().Error; err != nil {
		t.Fatalf("Commit should not raise error")
	}

	if err := tx.Rollback().Error; err == nil {
		t.Fatalf("Rollback after commit should raise error")
	}
}

func TestTransactionWithSavePoint(t *testing.T) {
	tx := DB.Begin()

	user := *GetUser("transaction-save-point", Config{})
	gorm.G[User](tx).Create(context.Background(), &user)

	if err := txFirstUserByName(tx, user.Name); err != nil {
		t.Fatalf("Should find saved record")
	}

	if err := tx.SavePoint("save_point1").Error; err != nil {
		t.Fatalf("Failed to save point, got error %v", err)
	}

	user1 := *GetUser("transaction-save-point-1", Config{})
	gorm.G[User](tx).Create(context.Background(), &user1)

	if err := txFirstUserByName(tx, user1.Name); err != nil {
		t.Fatalf("Should find saved record")
	}

	if err := tx.RollbackTo("save_point1").Error; err != nil {
		t.Fatalf("Failed to save point, got error %v", err)
	}

	if err := txFirstUserByName(tx, user1.Name); err == nil {
		t.Fatalf("Should not find rollbacked record")
	}

	if err := tx.SavePoint("save_point2").Error; err != nil {
		t.Fatalf("Failed to save point, got error %v", err)
	}

	user2 := *GetUser("transaction-save-point-2", Config{})
	gorm.G[User](tx).Create(context.Background(), &user2)

	if err := txFirstUserByName(tx, user2.Name); err != nil {
		t.Fatalf("Should find saved record")
	}

	if err := tx.Commit().Error; err != nil {
		t.Fatalf("Failed to commit, got error %v", err)
	}

	if err := txFirstUserByName(DB, user.Name); err != nil {
		t.Fatalf("Should find saved record")
	}

	if err := txFirstUserByName(DB, user1.Name); err == nil {
		t.Fatalf("Should not find rollbacked record")
	}

	if err := txFirstUserByName(DB, user2.Name); err != nil {
		t.Fatalf("Should find saved record")
	}
}

func TestNestedTransactionWithBlock(t *testing.T) {
	var (
		user  = *GetUser("transaction-nested", Config{})
		user1 = *GetUser("transaction-nested-1", Config{})
		user2 = *GetUser("transaction-nested-2", Config{})
	)

	if err := DB.Transaction(func(tx *gorm.DB) error {
		gorm.G[User](tx).Create(context.Background(), &user)

		if err := txFirstUserByName(tx, user.Name); err != nil {
			t.Fatalf("Should find saved record")
		}

		if err := tx.Transaction(func(tx1 *gorm.DB) error {
			gorm.G[User](tx1).Create(context.Background(), &user1)

			if err := txFirstUserByName(tx1, user1.Name); err != nil {
				t.Fatalf("Should find saved record")
			}

			return errors.New("rollback")
		}); err == nil {
			t.Fatalf("nested transaction should returns error")
		}

		if err := txFirstUserByName(tx, user1.Name); err == nil {
			t.Fatalf("Should not find rollbacked record")
		}

		if err := tx.Transaction(func(tx2 *gorm.DB) error {
			gorm.G[User](tx2).Create(context.Background(), &user2)

			if err := txFirstUserByName(tx2, user2.Name); err != nil {
				t.Fatalf("Should find saved record")
			}

			return nil
		}); err != nil {
			t.Fatalf("nested transaction returns error: %v", err)
		}

		if err := txFirstUserByName(tx, user2.Name); err != nil {
			t.Fatalf("Should find saved record")
		}
		return nil
	}); err != nil {
		t.Fatalf("no error should return, but got %v", err)
	}

	if err := txFirstUserByName(DB, user.Name); err != nil {
		t.Fatalf("Should find saved record")
	}

	if err := txFirstUserByName(DB, user1.Name); err == nil {
		t.Fatalf("Should not find rollbacked record")
	}

	if err := txFirstUserByName(DB, user2.Name); err != nil {
		t.Fatalf("Should find saved record")
	}
}

func TestDeeplyNestedTransactionWithBlockAndWrappedCallback(t *testing.T) {
	transaction := func(ctx context.Context, db *gorm.DB, callback func(ctx context.Context, db *gorm.DB) error) error {
		return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return callback(ctx, tx)
		})
	}
	var (
		user  = *GetUser("transaction-nested", Config{})
		user1 = *GetUser("transaction-nested-1", Config{})
		user2 = *GetUser("transaction-nested-2", Config{})
	)

	if err := transaction(context.Background(), DB, func(ctx context.Context, tx *gorm.DB) error {
		gorm.G[User](tx).Create(context.Background(), &user)

		if err := txFirstUserByName(tx, user.Name); err != nil {
			t.Fatalf("Should find saved record")
		}

		if err := transaction(ctx, tx, func(ctx context.Context, tx1 *gorm.DB) error {
			gorm.G[User](tx1).Create(context.Background(), &user1)

			if err := txFirstUserByName(tx1, user1.Name); err != nil {
				t.Fatalf("Should find saved record")
			}

			if err := transaction(ctx, tx1, func(ctx context.Context, tx2 *gorm.DB) error {
				gorm.G[User](tx2).Create(context.Background(), &user2)

				if err := txFirstUserByName(tx2, user2.Name); err != nil {
					t.Fatalf("Should find saved record")
				}

				return errors.New("inner rollback")
			}); err == nil {
				t.Fatalf("nested transaction has no error")
			}

			return errors.New("rollback")
		}); err == nil {
			t.Fatalf("nested transaction should returns error")
		}

		if err := txFirstUserByName(tx, user1.Name); err == nil {
			t.Fatalf("Should not find rollbacked record")
		}

		if err := txFirstUserByName(tx, user2.Name); err != nil {
			t.Fatalf("Should find saved record")
		}
		return nil
	}); err != nil {
		t.Fatalf("no error should return, but got %v", err)
	}

	if err := txFirstUserByName(DB, user.Name); err != nil {
		t.Fatalf("Should find saved record")
	}

	if err := txFirstUserByName(DB, user1.Name); err == nil {
		t.Fatalf("Should not find rollbacked parent record")
	}

	if err := txFirstUserByName(DB, user2.Name); err != nil {
		t.Fatalf("Should not find rollbacked nested record")
	}
}

func TestDisabledNestedTransaction(t *testing.T) {
	var (
		user  = *GetUser("transaction-nested", Config{})
		user1 = *GetUser("transaction-nested-1", Config{})
		user2 = *GetUser("transaction-nested-2", Config{})
	)

	if err := DB.Session(&gorm.Session{DisableNestedTransaction: true}).Transaction(func(tx *gorm.DB) error {
		gorm.G[User](tx).Create(context.Background(), &user)

		if err := txFirstUserByName(tx, user.Name); err != nil {
			t.Fatalf("Should find saved record")
		}

		if err := tx.Transaction(func(tx1 *gorm.DB) error {
			gorm.G[User](tx1).Create(context.Background(), &user1)

			if err := txFirstUserByName(tx1, user1.Name); err != nil {
				t.Fatalf("Should find saved record")
			}

			return errors.New("rollback")
		}); err == nil {
			t.Fatalf("nested transaction should returns error")
		}

		if err := txFirstUserByName(tx, user1.Name); err != nil {
			t.Fatalf("Should not rollback record if disabled nested transaction support")
		}

		if err := tx.Transaction(func(tx2 *gorm.DB) error {
			gorm.G[User](tx2).Create(context.Background(), &user2)

			if err := txFirstUserByName(tx2, user2.Name); err != nil {
				t.Fatalf("Should find saved record")
			}

			return nil
		}); err != nil {
			t.Fatalf("nested transaction returns error: %v", err)
		}

		if err := txFirstUserByName(tx, user2.Name); err != nil {
			t.Fatalf("Should find saved record")
		}
		return nil
	}); err != nil {
		t.Fatalf("no error should return, but got %v", err)
	}

	if err := txFirstUserByName(DB, user.Name); err != nil {
		t.Fatalf("Should find saved record")
	}

	if err := txFirstUserByName(DB, user1.Name); err != nil {
		t.Fatalf("Should not rollback record if disabled nested transaction support")
	}

	if err := txFirstUserByName(DB, user2.Name); err != nil {
		t.Fatalf("Should find saved record")
	}
}

func TestTransactionOnClosedConn(t *testing.T) {
	DB, err := OpenTestConnection(&gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect database, got error %v", err)
	}
	rawDB, _ := DB.DB()
	rawDB.Close()

	if err := DB.Transaction(func(tx *gorm.DB) error {
		return nil
	}); err == nil {
		t.Errorf("should returns error when commit with closed conn, got error %v", err)
	}

	if err := DB.Session(&gorm.Session{PrepareStmt: true}).Transaction(func(tx *gorm.DB) error {
		return nil
	}); err == nil {
		t.Errorf("should returns error when commit with closed conn, got error %v", err)
	}
}

func TestTransactionWithHooks(t *testing.T) {
	ctx := context.Background()
	user := GetUser("tTestTransactionWithHooks", Config{Account: true})
	gorm.G[User](DB).Create(ctx, user)

	var err error
	err = DB.Transaction(func(tx *gorm.DB) error {
		return tx.Table("users").Limit(1).Transaction(func(tx2 *gorm.DB) error {
			return tx2.Scan(&User{}).Error
		})
	})
	if err != nil {
		t.Error(err)
	}

	// method with hooks
	err = DB.Transaction(func(tx1 *gorm.DB) error {
		// callMethod do
		if _, err := gorm.G[User](tx1).Find(ctx); err != nil {
			return err
		}
		tx2 := tx1.Session(&gorm.Session{NewDB: true})
		// trx in hooks
		return tx2.Transaction(func(tx3 *gorm.DB) error {
			_, err := gorm.G[Account](tx3).WhereRaw("user_id = ?", user.ID).Delete(ctx)
			return err
		})
	})
	if err != nil {
		t.Error(err)
	}
}

func TestTransactionWithDefaultTimeout(t *testing.T) {
	db, err := OpenTestConnection(&gorm.Config{DefaultTransactionTimeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("failed to connect database, got error %v", err)
	}

	tx := db.Begin()
	time.Sleep(3 * time.Second)
	if _, err = gorm.G[User](tx).Find(context.Background()); err == nil {
		t.Errorf("should return error when transaction timeout, got error %v", err)
	}
}

func txFirstUserByName(db *gorm.DB, name string) error {
	_, err := gorm.G[User](db).Where(UserCols.Name.Eq(name)).First(context.Background())
	return err
}
