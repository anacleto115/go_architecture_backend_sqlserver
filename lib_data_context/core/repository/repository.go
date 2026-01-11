package repository;

import (
    "fmt";
    "time";
    "reflect";
	i_parser "golang/lib_domain_context/i_parser";
	i_connection "golang/lib_data_core/core/i_connection";
	connection_sql "golang/lib_data_context/core/connection_sql";
	parameters "golang/lib_data_core/core/parameters";
)

type Repository[T any] struct {
	Parser				i_parser.IParser[T];
	Connection			i_connection.IConnection;
}

func (x *Repository[T]) Constructor() *Repository[T] {
	return x;
}

func (x *Repository[T]) Load(data map[string]any) {
	if data == nil || data["Connection"] == nil {
		x.Connection = new(connection_sql.ConnectionSQL).Constructor(data["stringConnection"].(string));
	} else {
		x.Connection = data["Connection"].(i_connection.IConnection);
	}

	if data["KeepConnection"] != nil {
		data["Connection"] = x.Connection;
	}
}

func (x *Repository[T]) Execute(data map[string]any) map[string]any {
	var response = make(map[string]any, 0);
    x.Load(data);
	if data["Open"] == nil || data["Open"].(bool) {
        x.Connection.Open();
    }
     
    var stringParameters string = "";
    var parameters []*parameters.Parameters = data["Parameters"].([]*parameters.Parameters);
	for _, item := range parameters {
        stringParameters = x.concatParams(stringParameters, x.getValue(item.GetValue()));
	}
    stringParameters = x.concatParams(stringParameters, "'Services', '127.0.0.1', @result OUT; SELECT @result;");

    x.Connection.CreateCommand("DECLARE @result INT; EXEC " + data["Procedure"].(string) + stringParameters);
    var dataSet []any = x.Connection.ExecuteQuery();

    var list []T = []T{};
	for _, item := range dataSet {
        list = append(list, x.Parser.CreateEntity(item.([]any)));
	}

	if data["Close"] != nil && data["Close"].(bool) {
        x.Connection.Close();
    }

    response["Entities"] = list;
    response["Response"] = "OK";
    return response;
}

func (x *Repository[T]) ExecuteNonQuery(data map[string]any) map[string]any {
	var response = make(map[string]any, 0);
    x.Load(data);
	if data["Open"] == nil || data["Open"].(bool) {
        x.Connection.Open();
    }
    
    var stringParameters string = "";
    var parameters []*parameters.Parameters = data["Parameters"].([]*parameters.Parameters);
	for _, item := range parameters {
        stringParameters = x.concatParams(stringParameters, x.getValue(item.GetValue()));
	}
    stringParameters = x.concatParams(stringParameters, "'Services', '127.0.0.1', @result OUT; SELECT @result;");

    x.Connection.CreateCommand("DECLARE @result INT; EXEC " + data["Procedure"].(string) + stringParameters);
    var result = x.Connection.ExecuteNonQuery();

	if data["Close"] != nil && data["Close"].(bool) {
        x.Connection.Close();
    }

    response["Result"] = result;
    response["Response"] = "OK";
    return response;
}

func (x *Repository[T]) concatParams(temp string, data string) string {
    if temp == "" {
        temp = " " + data;
        return temp;
    }
    return temp + "," + data;
}

func (x *Repository[T]) getValue(data any) string {
    if data == nil {
        return "NULL";
    }
    var temp = "";
    if reflect.TypeOf(data).String() == "time.Time" {
        var date = data.(time.Time);
        temp = fmt.Sprintf("%d-%02d-%02d %02d:%02d:%02d", date.Year(), date.Month(), date.Day(), date.Hour(), date.Minute(), date.Second());
        return "'" + temp + "'";
    } 
    
    temp = fmt.Sprint(data);
    if temp == "" {
        return "NULL";
    }
    return "'" + temp + "'";
}