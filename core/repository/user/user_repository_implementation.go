package repository

import (
	"database/sql"
	"errors"
	"gins/core/repository/user/query"
	"gins/model/domain"
)

type UserRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (repo *UserRepositoryImpl) FindById(id string) (domain.UserLoanDetail, error) {

	query := query.GET_BY_ID

	rows, err := repo.db.Query(query, id)

	User := domain.UserLoanDetail{}

	if err != nil {
		return User, errors.New(err.Error())
	}

	defer rows.Close()

	for rows.Next() {
		err := rows.Scan(&User.Loan_id, &User.Customer_id, &User.Loan_alias, &User.Loan_amount, &User.Loan_payback, &User.Company_id, &User.Underwriting_time, &User.Full_name)
		if err != nil {
			panic(err)
		}
	}

	return User, nil
}

func (repo *UserRepositoryImpl) FindByAll() ([]domain.User, error) {
	query := query.GET_ALL

	rows, err := repo.db.Query(query, 5)

	users := []domain.User{}

	if err != nil {
		return users, errors.New("Tidak ada data")
	}

	defer rows.Close()

	for rows.Next() {
		user := domain.User{}

		rows.Scan(&user.Full_name, &user.Email)

		users = append(users, user)
	}

	return users, nil

}

func (repo *UserRepositoryImpl) FindByLoan(limit int) ([]domain.UserLoan, error) {

	query := query.FIND_BY_LOAN

	rows, err := repo.db.Query(query, limit)

	data := []domain.UserLoan{}

	if err != nil {
		return data, errors.New("Tidak ada data")
	}

	defer rows.Close()

	for rows.Next() {
		datas := domain.UserLoan{}

		err := rows.Scan(&datas.Loan_id, &datas.Customer_id, &datas.Loan_alias, &datas.Loan_amount, &datas.Loan_payback, &datas.Company_id, &datas.Underwriting_time, &datas.Company_name, &datas.Full_name)

		if err != nil {
			panic(err)
		}

		data = append(data, datas)
	}

	return data, nil

}

func (repo *UserRepositoryImpl) GetTotalByStatus(status int) domain.UserLoanStatus {

	query := query.GET_TOTAL_BY_STATUS

	rows, _ := repo.db.Query(query, status)

	UserStatus := domain.UserLoanStatus{}

	defer rows.Close()

	for rows.Next() {
		rows.Scan(&UserStatus.TotalData)
	}

	return UserStatus

}

func (repo *UserRepositoryImpl) GetTotalLoanAmmount(status int) domain.UserLoanAmmount {

	query := query.GET_TOTAL_BY_LOAN_AMMOUNT

	rows, _ := repo.db.Query(query, status)

	UserStatus := domain.UserLoanAmmount{}

	defer rows.Close()

	for rows.Next() {
		rows.Scan(&UserStatus.TotalAmmount)
	}

	return UserStatus

}
