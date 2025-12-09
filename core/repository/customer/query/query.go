package query_cust

const SQL_GET_CUSTOMERS = "select sc.customer_id , sc.customer_status , sc.full_name  , sc.gender , sc.identification_number , sc.place_of_birth , sc.date_of_birth  from sv_customer sc limit $1"

const SQL_GET_CUSTOMERS_BY_ID = "select sc.customer_id , sc.customer_status , sc.full_name  , sc.gender , sc.identification_number  ,sc.place_of_birth , sc.date_of_birth  from sv_customer sc where sc.customer_id = $1"
