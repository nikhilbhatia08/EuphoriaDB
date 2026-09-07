package query

import (
	"fmt"
	"time"

	"github.com/nikhilbhatia08/EuphoriaDB/index"
	"github.com/nikhilbhatia08/EuphoriaDB/table"
)

type IndexedScan struct {
	tableScan *table.TableScan
	idx index.Index
	value interface{}
}

func NewIndexedScan(tableScan *table.TableScan, idx index.Index, value interface{}) (*IndexedScan, error) {
	indexedScan := &IndexedScan{
		tableScan: tableScan,
		idx: idx,
		value: value,
	}
	if err := indexedScan.BeforeFirst(); err != nil {
		return nil, fmt.Errorf("error moving to the start. err: %w", err)
	}

	return indexedScan, nil
}

func (is *IndexedScan) BeforeFirst() error {
	return is.idx.BeforeFirst(is.value)
}

func (is *IndexedScan) Next() (bool, error) {
	next, err := is.idx.Next()
	if err != nil {
		return false, err
	}
	if !next {
		return false, nil
	}

	dataRID, err := is.idx.GetDataRID()
	if err != nil {
		return false, nil
	}

	return next, is.tableScan.MoveToRecordID(dataRID)
}

func (is *IndexedScan) GetInt(fieldName string) (int, error) {
	return is.tableScan.GetInt(fieldName)
}

func (is *IndexedScan) GetString(fieldName string) (string, error) {
	return is.tableScan.GetString(fieldName)
}

func (is *IndexedScan) GetDate(fieldName string) (time.Time, error) {
	return is.tableScan.GetDate(fieldName)
}

func (is *IndexedScan) GetBool(fieldName string) (bool, error) {
	return is.tableScan.GetBool(fieldName)
}

func (is *IndexedScan) GetVal(fieldName string) (interface{}, error) {
	return is.tableScan.GetVal(fieldName)
}

func (is *IndexedScan) HasField(fieldName string) bool {
	return is.tableScan.HasField(fieldName)
}

func (is *IndexedScan) Close() {
	is.idx.Close()
	is.tableScan.Close()
}