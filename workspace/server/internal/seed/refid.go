package seed

import (
	"crypto/sha1"
	"fmt"
)

// placeRefID derives the row's stable uuid from its OSM id, so re-importing updates the
// same place instead of adding a twin (places.ref_id is UNIQUE).
func placeRefID(osmType string, osmID int64) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("osm:%s/%d", osmType, osmID)))
	sum[6] = sum[6]&0x0f | 0x50 // RFC 4122 version 5 (name-based, sha1)
	sum[8] = sum[8]&0x3f | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
}
