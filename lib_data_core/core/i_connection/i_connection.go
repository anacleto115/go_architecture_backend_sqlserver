package i_connection;

type IConnection interface {
	Open();
	Close();
	ExecuteQuery() []any;
	CreateCommand(name string) any;
	ExecuteNonQuery() int64;
}