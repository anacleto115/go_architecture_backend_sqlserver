package connection_sql;

import (
	"database/sql";
	_ "github.com/denisenkom/go-mssqldb";
	i_connection "golang/lib_data_core/core/i_connection";
)

type ConnectionSQL struct {
	i_connection.IConnection;
	connection					*sql.DB;
	command						*sql.Rows;
	stringConnection			string;
}

func (x *ConnectionSQL) Constructor(stringConnection string) *ConnectionSQL {
	x.stringConnection = stringConnection;
	return x;
}

func (x *ConnectionSQL) Open() {
	x.connection, _ = sql.Open("mssql", x.stringConnection);
}

func (x *ConnectionSQL) Close() {
	x.connection.Close();
}

func (x *ConnectionSQL) CreateCommand(name string) any {
	x.command, _ = x.connection.Query(name);
	return x.command;
}

func (x *ConnectionSQL) ExecuteQuery() []any {
	var response []any = []any{};
	var cols, _ = x.command.Columns();
	var temp = make([]interface{}, len(cols));

	for x.command.Next() {
		for i,_ := range temp {
			temp[i] = &temp[i]
		}
		x.command.Scan(temp...);
		response = append(response, x.toList(temp));
	}
	return response;
}

func (x *ConnectionSQL) toList(data []interface{}) []any {
	var response []any = []any{};
	for _, item := range data {
		response = append(response, item);
	}
	return response;
}

func (x *ConnectionSQL) ExecuteNonQuery() int64 {
	var response int64 = 0;
	for x.command.Next() {
		x.command.Scan(&response);
	}
	return response;
}