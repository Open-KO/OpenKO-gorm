package kogen

import (
	"fmt"
	mssql "github.com/microsoft/go-mssqldb"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	_KodbVersionDatabaseNbr = "GAME"
	_KodbVersionTableName   = "OPENKO_DB_VERSION"
)

func init() {
	ModelList = append(ModelList, &KodbVersion{})
}

// KodbVersion Used to synchronize OpenKO-db database changes via the kodb-util tool
type KodbVersion struct {
	Id           int            `gorm:"column:id;type:int;not null;autoIncrement" json:"id"`
	Commit       mssql.VarChar  `gorm:"column:commit;type:varchar(40);not null" json:"commit"`
	JobType      uint8          `gorm:"column:jobType;type:tinyint;not null" json:"jobType"`
	ErrorMessage *mssql.VarChar `gorm:"column:errorMessage;type:varchar(1024)" json:"errorMessage,omitempty"`
}

// GetDatabaseName Returns the table's database name
func (this KodbVersion) GetDatabaseName() string {
	return GetDatabaseName(_KodbVersionDatabaseNbr)
}

// TableName Returns the table name
func (this KodbVersion) TableName() string {
	return _KodbVersionTableName
}

// GetInsertString Returns the insert statement for the table populated with record from the object
func (this KodbVersion) GetInsertString() string {
	return fmt.Sprintf("INSERT INTO [OPENKO_DB_VERSION] ([id], [commit], [jobType], [errorMessage]) VALUES\n(%s, %s, %s, %s)", GetOptionalDecVal(&this.Id),
		GetOptionalVarCharVal(&this.Commit, false),
		GetOptionalDecVal(&this.JobType),
		GetOptionalVarCharVal(this.ErrorMessage, false))
}

// GetInsertHeader Returns the header for the table insert dump (insert into table (cols) values
func (this KodbVersion) GetInsertHeader() string {
	return "INSERT INTO [OPENKO_DB_VERSION] ([id], [commit], [jobType], [errorMessage]) VALUES\n"
}

// GetInsertData Returns the record data for the table insert dump
func (this KodbVersion) GetInsertData() string {
	return fmt.Sprintf("(%s, %s, %s, %s)", GetOptionalDecVal(&this.Id),
		GetOptionalVarCharVal(&this.Commit, false),
		GetOptionalDecVal(&this.JobType),
		GetOptionalVarCharVal(this.ErrorMessage, false))
}

// GetCreateTableString Returns the create table statement for this object
func (this KodbVersion) GetCreateTableString() string {
	query := "CREATE TABLE [OPENKO_DB_VERSION] (\n\t[id] int NOT NULL IDENTITY(1,1),\n\t[commit] varchar(40) NOT NULL,\n\t[jobType] tinyint NOT NULL,\n\t[errorMessage] varchar(1024)\n\tCONSTRAINT [PK_OPENKO_DB_VERSION] PRIMARY KEY CLUSTERED ([Id])\n)\nGO\n"
	return fmt.Sprintf("USE [%[1]s]\nGO\n\n%[2]s", this.GetDatabaseName(), query)
}

// SelectClause Returns a safe select clause for the model
func (this KodbVersion) SelectClause() (selectClause clause.Select) {
	return _KodbVersionSelectClause
}

// GetAllTableData Returns a list of all table data
func (this KodbVersion) GetAllTableData(db *gorm.DB) (results []Model, err error) {
	res := []KodbVersion{}
	rawSql := "SELECT [id], [commit], [jobType], [errorMessage] FROM [OPENKO_DB_VERSION]"
	err = db.Raw(rawSql).Find(&res).Error
	if err != nil {
		return nil, err
	}
	for i := range res {
		results = append(results, &res[i])
	}
	return results, nil
}

var _KodbVersionSelectClause = clause.Select{
	Columns: []clause.Column{
		clause.Column{
			Name: "[id]",
		},
		clause.Column{
			Name: "[commit]",
		},
		clause.Column{
			Name: "[jobType]",
		},
		clause.Column{
			Name: "[errorMessage]",
		},
	},
}
