package query

const GET_BY_ID = "select slr.* , sc.full_name from (select sl.loan_id , sl.customer_id , sl.loan_alias , sl.loan_amount , sl.loan_payback , sl.company_id , sl.underwriting_time from sv_loan sl where sl.loan_id = $1) as slr left join sv_customer sc on sc.customer_id = slr.customer_id"

const GET_ALL = "select full_name , email from sv_user limit $1"

const FIND_BY_LOAN = "select scr.*, scs.full_name from ( select slr.* , sc.company_name  from (select sl.loan_id , sl.customer_id , sl.loan_alias , sl.loan_amount , sl.loan_payback , sl.company_id , sl.underwriting_time  from sv_loan sl where sl.company_id is not null and sl.underwriting_time is not null limit $1) as slr left join sv_company as sc on slr.company_id = sc.company_id ) as scr left join sv_customer as scs on scr.customer_id = scs.customer_id"

const GET_TOTAL_BY_STATUS = "select count(*) as totalData from sv_loan sl where sl.loan_status_id = $1"

const GET_TOTAL_BY_LOAN_AMMOUNT = "select sum(sl.loan_amount) as total_dana from sv_loan sl where sl.loan_status_id = $1"
