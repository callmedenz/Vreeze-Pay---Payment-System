package wallet

import (
	"context"
	"fmt"
	"runtime/trace"

	"github.com/callmedenz/payments/internal/wallet/walletdb"
	"github.com/google/uuid"
)

//Posting is only one line of transaction : money in or out of 1 account.

type Posting struct {
	AccountID			uuid.UUID
	Direction 		Direction
	Amount				int64
	Currency			string
}


//New transaction is a transaction we want to record.
type NewTransaction struct{
	Description 				string
	Postings 						[]Posting
}

//Transaction is a posted journal entry, together with its entries.
type Transaction struct {
	walletdb.Transaction 
	Entries []Entry `json:"entries"`
}

//inTx runs func inside a database transaction, handling it queries bound to that transaction. It commit when fn returns nil, and rolls back otherwise.
func (s *Store) inTx(ctx context.Context, fn func(q*walletdb.Queries) error) error{
	tx, err := s.pool.Begin(ctx)
	if err != nil{
		return fmt.Errorf("begin %w", err)
	}


	//Rollback is no op once the transaction has commited, so deffering it convers every early return, and even a panic, in one line
	defer tx.Rollback(ctx)

	if err != fn(s.q.WithTx(tx); err != nil){
		return err
	}	

	//Deffered constraints, like our balance check, run here at commit.
	if err := tx.Commit(ctx); err != nil{
		return fmt.Errorf("commit: %w", err)
	}
	return nil 
	
}


//PostTransaction records a transaction and all its entries atomically: either every entry is stored or none are stored. 
// Postgres rejects the whole things at commit it its debits and credits dont balance.
func(s *Store) PostTransaction(ctx context.Context, nt NewTransaction) (Transaction, error) {
	var posted Transaction
	err := s.inTx(ctx, func(q*walletdb.Queries) error {
		journal, err := q.CreateTransaction(ctx, nt.Description)
		if err != nil {
			return fmt.Errorf("insert transaction: %w", err)
		}
		posted.Transaction = journal

		for _, p := range nt.Postings {
			entry, err := q.CreateEntry(ctx, walletdb.CreateEntryParams{
				TransactionID: journal.ID,
				AccountID: 		 p.AccountID,
				Direction: 		 p.Direction,
				Amount: 			 p.Amount,
				Currency:      p.Currency,
			})

			if err != nil{
				return fmt.Errorf("insert entry: %w", err)
			}
			posted.Entries = append(posted.Entries, entry)
		}

		return nil
	})
	if err != nil{
		return Transaction{}, fmt.Errorf("post transaction: %w", err)
	}
	return posted, nil
}
 


