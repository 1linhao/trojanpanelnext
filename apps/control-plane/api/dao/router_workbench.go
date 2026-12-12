package dao

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"trojan-panel/model"
	workbench "trojan-panel/service/routerworkbench"
)

const routerID = "varchar(128) CHARACTER SET ascii COLLATE ascii_bin"

//go:embed router_default.json
var routerDefault []byte

var routerSchema = []string{
	`CREATE TABLE IF NOT EXISTS router_profiles (
		id ` + routerID + ` PRIMARY KEY, name varchar(255) NOT NULL, use_all_panel_nodes boolean NOT NULL,
		geo_source_id ` + routerID + ` NULL, node_ids_json JSON NOT NULL,
		routing_fallback varchar(134) CHARACTER SET ascii NOT NULL, updated_at varchar(40) NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS router_state (
		id tinyint PRIMARY KEY, active_profile_id ` + routerID + ` NULL,
		FOREIGN KEY (active_profile_id) REFERENCES router_profiles(id)
	) ENGINE=InnoDB`,
	`CREATE TABLE IF NOT EXISTS router_proxy_groups (
		profile_id ` + routerID + ` NOT NULL, id ` + routerID + ` NOT NULL, entry_order int NOT NULL,
		name varchar(255) NOT NULL, strategy varchar(20) NOT NULL, matcher_type varchar(10) NOT NULL,
		members_json JSON NOT NULL, test_url text NULL, interval_sec int NOT NULL, sort_order int NOT NULL,
		PRIMARY KEY (profile_id,id), FOREIGN KEY (profile_id) REFERENCES router_profiles(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS router_routing_rule_groups (
		profile_id ` + routerID + ` NOT NULL, id ` + routerID + ` NOT NULL, entry_order int NOT NULL,
		rule_group JSON NOT NULL, PRIMARY KEY (profile_id,id),
		FOREIGN KEY (profile_id) REFERENCES router_profiles(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS router_dns_configs (
		profile_id ` + routerID + ` PRIMARY KEY, dns JSON NOT NULL,
		FOREIGN KEY (profile_id) REFERENCES router_profiles(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS router_template_overrides (
		profile_id ` + routerID + ` NOT NULL, client_type varchar(20) NOT NULL,
		template_content longtext NOT NULL, enabled boolean NOT NULL, PRIMARY KEY (profile_id,client_type),
		FOREIGN KEY (profile_id) REFERENCES router_profiles(id) ON DELETE CASCADE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS router_custom_nodes (
		id ` + routerID + ` PRIMARY KEY, name varchar(255) NOT NULL, node_json JSON NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS router_node_meta (
		id ` + routerID + ` PRIMARY KEY, platforms_json JSON NOT NULL, is_local_only boolean NOT NULL, enabled boolean NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	`CREATE TABLE IF NOT EXISTS router_geo_sources (
		id ` + routerID + ` PRIMARY KEY, name varchar(255) NOT NULL, source_json JSON NOT NULL
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
}

var routerPermissions = []struct{ method, path string }{
	{"GET", "bootstrap"}, {"GET", "profile"}, {"POST", "profile/save"}, {"POST", "profile/activate"}, {"POST", "profile/delete"},
	{"POST", "node/save"}, {"POST", "node/delete"}, {"POST", "geoSource/save"}, {"POST", "geoSource/delete"},
	{"POST", "geoSource/sync"}, {"GET", "geoSource/tags"}, {"POST", "importDae"}, {"POST", "preview"}, {"POST", "simulate"},
}

func migrateRouterWorkbench() error {
	for _, statement := range routerSchema {
		if _, err := db.Exec(statement); err != nil {
			return err
		}
	}
	if _, err := db.Exec("INSERT IGNORE INTO router_state (id) VALUES (1)"); err != nil {
		return err
	}
	return routerWrite(func(tx *sql.Tx, active string) error {
		if active == "" {
			var seed struct {
				GeoSource workbench.GeoSource `json:"geo_source"`
				Draft     workbench.Draft     `json:"draft"`
			}
			if err := json.Unmarshal(routerDefault, &seed); err != nil {
				return err
			}
			seed.Draft.Normalize()
			if err := workbench.ValidateDraft(seed.Draft); err != nil {
				return err
			}
			data, err := json.Marshal(seed.GeoSource)
			if err != nil {
				return err
			}
			if _, err := tx.Exec("INSERT IGNORE INTO router_geo_sources (id,name,source_json) VALUES (?,?,?)",
				seed.GeoSource.ID, seed.GeoSource.Name, data); err != nil {
				return err
			}
			if err := saveRouterDraft(tx, seed.Draft); err != nil {
				return err
			}
		}
		for _, permission := range routerPermissions {
			path := "/api/system/router/" + permission.path
			if _, err := tx.Exec(`INSERT INTO casbin_rule (p_type,v0,v1,v2,v3,v4,v5)
				SELECT 'p','sysadmin',?,?,'','','' FROM DUAL WHERE NOT EXISTS
				(SELECT 1 FROM casbin_rule WHERE p_type='p' AND v0='sysadmin' AND v1=? AND v2=?)`,
				path, permission.method, path, permission.method); err != nil {
				return err
			}
		}
		_, err := tx.Exec("DELETE FROM casbin_rule WHERE p_type='p' AND v1 IN ('/api/system/clientRouting','/api/system/clientRouting/publish','/api/system/clientRouting/activate','/api/system/clientRouting/delete')")
		return err
	})
}

type routerReader interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

func routerWrite(write func(*sql.Tx, string) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	active, err := lockRouterState(tx)
	if err != nil {
		return err
	}
	if err := write(tx, active); err != nil {
		return err
	}
	return tx.Commit()
}

func lockRouterState(tx *sql.Tx) (string, error) {
	var active string
	err := tx.QueryRow("SELECT COALESCE(active_profile_id,'') FROM router_state WHERE id=1 FOR UPDATE").Scan(&active)
	return active, err
}

type routerScanner interface{ Scan(...any) error }

func scanRouterRows[T any](reader routerReader, query string, scan func(routerScanner) (T, error), args ...any) ([]T, error) {
	rows, err := reader.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanRouterJSON[T any](row routerScanner) (item T, err error) {
	var data []byte
	if err = row.Scan(&data); err != nil {
		return item, err
	}
	err = json.Unmarshal(data, &item)
	return item, err
}

const routerProfileSelect = `SELECT p.id,p.name,p.id=s.active_profile_id,p.use_all_panel_nodes,p.geo_source_id,p.node_ids_json,p.routing_fallback,p.updated_at
	FROM router_profiles p CROSS JOIN router_state s WHERE s.id=1`

func scanRouterProfile(row routerScanner) (p workbench.Profile, err error) {
	var ids []byte
	var updated string
	if err = row.Scan(&p.ID, &p.Name, &p.IsActive, &p.UseAllPanelNodes, &p.GeoSourceID, &ids, &p.RoutingFallback, &updated); err != nil {
		return
	}
	if p.UpdatedAt, err = time.Parse(time.RFC3339Nano, updated); err != nil {
		return
	}
	err = json.Unmarshal(ids, &p.NodeIDs)
	return
}

func RouterProfiles() ([]workbench.Profile, error) {
	return scanRouterRows(db, routerProfileSelect+" ORDER BY p.name,p.id", scanRouterProfile)
}

func loadRouterDraft(reader routerReader, id string) (d workbench.Draft, err error) {
	where := " AND p.id=?"
	args := []any{id}
	if id == "" {
		where, args = " AND p.id=s.active_profile_id", nil
	}
	if d.Profile, err = scanRouterProfile(reader.QueryRow(routerProfileSelect+where, args...)); err != nil {
		return
	}
	id = d.Profile.ID
	d.Groups, err = scanRouterRows(reader, `SELECT id,name,strategy,matcher_type,members_json,test_url,interval_sec,sort_order
		FROM router_proxy_groups WHERE profile_id=? ORDER BY sort_order,entry_order`, func(row routerScanner) (g workbench.ProxyGroup, err error) {
		var members []byte
		err = row.Scan(&g.ID, &g.Name, &g.Strategy, &g.MatcherType, &members, &g.TestURL, &g.IntervalSec, &g.SortOrder)
		g.Members = members
		return
	}, id)
	if err != nil {
		return
	}
	d.Routing, err = scanRouterRows(reader, `SELECT rule_group FROM router_routing_rule_groups WHERE profile_id=? ORDER BY entry_order`, scanRouterJSON[workbench.RuleGroup], id)
	if err != nil {
		return
	}
	d.DNS, err = scanRouterJSON[workbench.DNSConfig](reader.QueryRow("SELECT dns FROM router_dns_configs WHERE profile_id=?", id))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return
	}
	d.Templates, err = scanRouterRows(reader, `SELECT client_type,template_content,enabled FROM router_template_overrides
		WHERE profile_id=? ORDER BY client_type`, func(row routerScanner) (t workbench.TemplateOverride, err error) {
		err = row.Scan(&t.ClientType, &t.TemplateContent, &t.Enabled)
		return
	}, id)
	d.Normalize()
	return
}

func RouterDraft(id string) (workbench.Draft, error) {
	tx, err := db.Begin()
	if err != nil {
		return workbench.Draft{}, err
	}
	defer tx.Rollback()
	draft, err := loadRouterDraft(tx, id)
	if err != nil {
		return draft, err
	}
	return draft, tx.Commit()
}

func saveRouterDraft(tx *sql.Tx, draft workbench.Draft) error {
	p := draft.Profile
	ids, err := json.Marshal(p.NodeIDs)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO router_profiles (id,name,use_all_panel_nodes,geo_source_id,node_ids_json,routing_fallback,updated_at)
		VALUES (?,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),use_all_panel_nodes=VALUES(use_all_panel_nodes),
		geo_source_id=VALUES(geo_source_id),node_ids_json=VALUES(node_ids_json),routing_fallback=VALUES(routing_fallback),updated_at=VALUES(updated_at)`,
		p.ID, p.Name, p.UseAllPanelNodes, p.GeoSourceID, ids, p.RoutingFallback, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	for _, table := range []string{"router_proxy_groups", "router_routing_rule_groups", "router_template_overrides"} {
		if _, err := tx.Exec("DELETE FROM "+table+" WHERE profile_id=?", p.ID); err != nil {
			return err
		}
	}
	for i, g := range draft.Groups {
		if _, err := tx.Exec(`INSERT INTO router_proxy_groups (profile_id,id,entry_order,name,strategy,matcher_type,members_json,test_url,interval_sec,sort_order)
			VALUES (?,?,?,?,?,?,?,?,?,?)`, p.ID, g.ID, i, g.Name, g.Strategy, g.MatcherType, []byte(g.Members), g.TestURL, g.IntervalSec, g.SortOrder); err != nil {
			return err
		}
	}
	for i, g := range draft.Routing {
		data, err := json.Marshal(g)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO router_routing_rule_groups (profile_id,id,entry_order,rule_group) VALUES (?,?,?,?)", p.ID, g.ID, i, data); err != nil {
			return err
		}
	}
	for _, t := range draft.Templates {
		if _, err := tx.Exec("INSERT INTO router_template_overrides (profile_id,client_type,template_content,enabled) VALUES (?,?,?,?)",
			p.ID, t.ClientType, t.TemplateContent, t.Enabled); err != nil {
			return err
		}
	}
	dns, err := json.Marshal(draft.DNS)
	if err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO router_dns_configs (profile_id,dns) VALUES (?,?) ON DUPLICATE KEY UPDATE dns=VALUES(dns)", p.ID, dns); err != nil {
		return err
	}
	if p.IsActive {
		_, err = tx.Exec("UPDATE router_state SET active_profile_id=? WHERE id=1", p.ID)
	}
	return err
}

func SaveRouterDraft(draft workbench.Draft, imported bool) (workbench.Draft, error) {
	var saved workbench.Draft
	err := routerWrite(func(tx *sql.Tx, _ string) error {
		if imported {
			old, err := loadRouterDraft(tx, draft.Profile.ID)
			switch {
			case err == nil:
				draft.Profile.UseAllPanelNodes = old.Profile.UseAllPanelNodes
				draft.Profile.GeoSourceID = old.Profile.GeoSourceID
				draft.Templates = old.Templates
				for _, id := range old.Profile.NodeIDs {
					if strings.HasPrefix(id, "tp-") {
						draft.Profile.NodeIDs = append(draft.Profile.NodeIDs, id)
					}
				}
			case !errors.Is(err, sql.ErrNoRows):
				return err
			}
			for _, node := range draft.Nodes {
				if err := saveRouterCustomNode(tx, node); err != nil {
					return err
				}
			}
		}
		if err := saveRouterDraft(tx, draft); err != nil {
			return err
		}
		var err error
		saved, err = loadRouterDraft(tx, draft.Profile.ID)
		return err
	})
	return saved, err
}

func ActivateRouterProfile(id string) error {
	return routerWrite(func(tx *sql.Tx, _ string) error {
		var found string
		if err := tx.QueryRow("SELECT id FROM router_profiles WHERE id=?", id).Scan(&found); err != nil {
			return err
		}
		_, err := tx.Exec("UPDATE router_state SET active_profile_id=? WHERE id=1", id)
		return err
	})
}

func DeleteRouterProfile(id string) error {
	return routerWrite(func(tx *sql.Tx, active string) error {
		if id == active {
			return fmt.Errorf("当前活动方案不能删除")
		}
		result, err := tx.Exec("DELETE FROM router_profiles WHERE id=?", id)
		return routerDeleted(result, err)
	})
}

func routerDeleted(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if count == 0 && err == nil {
		return sql.ErrNoRows
	}
	return err
}

func RouterCustomNodes() ([]workbench.Node, error) {
	return scanRouterRows(db, "SELECT node_json FROM router_custom_nodes ORDER BY name,id", scanRouterJSON[workbench.Node])
}

func RouterNodeMeta() (map[string]workbench.Node, error) {
	nodes, err := scanRouterRows(db, "SELECT id,platforms_json,is_local_only,enabled FROM router_node_meta", func(row routerScanner) (n workbench.Node, err error) {
		var platforms []byte
		if err = row.Scan(&n.ID, &platforms, &n.IsLocalOnly, &n.Enabled); err == nil {
			err = json.Unmarshal(platforms, &n.Platforms)
		}
		return
	})
	result := make(map[string]workbench.Node, len(nodes))
	for _, node := range nodes {
		result[node.ID] = node
	}
	return result, err
}

func saveRouterCustomNode(tx *sql.Tx, node workbench.Node) error {
	data, err := json.Marshal(node)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO router_custom_nodes (id,name,node_json) VALUES (?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),node_json=VALUES(node_json)",
		node.ID, node.Name, data)
	return err
}

func SaveRouterNode(node workbench.Node) error {
	return routerWrite(func(tx *sql.Tx, _ string) error {
		if node.PanelNodeID == nil {
			return saveRouterCustomNode(tx, node)
		}
		var id uint
		if err := tx.QueryRow("SELECT id FROM node WHERE id=?", *node.PanelNodeID).Scan(&id); err != nil {
			return err
		}
		platforms, err := json.Marshal(workbench.Array(node.Platforms))
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO router_node_meta (id,platforms_json,is_local_only,enabled) VALUES (?,?,?,?)
			ON DUPLICATE KEY UPDATE platforms_json=VALUES(platforms_json),is_local_only=VALUES(is_local_only),enabled=VALUES(enabled)`,
			node.ID, platforms, node.IsLocalOnly, node.Enabled)
		return err
	})
}

func DeleteRouterCustomNode(id string) error {
	return routerWrite(func(tx *sql.Tx, _ string) error {
		result, err := tx.Exec("DELETE FROM router_custom_nodes WHERE id=?", id)
		if err := routerDeleted(result, err); err != nil {
			return err
		}
		return removeRouterNodeReferences(tx, id)
	})
}

func PanelRouterID(id uint) string { return fmt.Sprintf("tp-%d", id) }

func deletePanelRouterNode(tx *sql.Tx, id uint) error {
	key := PanelRouterID(id)
	if _, err := tx.Exec("DELETE FROM router_node_meta WHERE id=?", key); err != nil {
		return err
	}
	return removeRouterNodeReferences(tx, key)
}

func removeRouterNodeReferences(tx *sql.Tx, id string) error {
	type reference struct {
		profile, id string
		ids         []string
	}
	scan := func(row routerScanner) (r reference, err error) {
		var data []byte
		if err = row.Scan(&r.profile, &r.id, &data); err == nil {
			err = json.Unmarshal(data, &r.ids)
		}
		return
	}
	remove := func(ids []string) ([]byte, error) {
		filtered := []string{}
		for _, current := range ids {
			if current != id {
				filtered = append(filtered, current)
			}
		}
		return json.Marshal(filtered)
	}
	profiles, err := scanRouterRows(tx, "SELECT id,'',node_ids_json FROM router_profiles WHERE JSON_CONTAINS(node_ids_json,JSON_QUOTE(?))", scan, id)
	if err != nil {
		return err
	}
	for _, profile := range profiles {
		data, err := remove(profile.ids)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE router_profiles SET node_ids_json=?,updated_at=? WHERE id=?", data, time.Now().UTC().Format(time.RFC3339Nano), profile.profile); err != nil {
			return err
		}
	}
	groups, err := scanRouterRows(tx, `SELECT profile_id,id,members_json FROM router_proxy_groups
		WHERE matcher_type='explicit' AND JSON_CONTAINS(members_json,JSON_QUOTE(?))`, scan, id)
	if err != nil {
		return err
	}
	for _, group := range groups {
		data, err := remove(group.ids)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE router_proxy_groups SET members_json=? WHERE profile_id=? AND id=?", data, group.profile, group.id); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("UPDATE router_profiles SET routing_fallback='direct',updated_at=? WHERE BINARY routing_fallback=?",
		time.Now().UTC().Format(time.RFC3339Nano), "node:"+id); err != nil {
		return err
	}
	type routeGroup struct {
		profile string
		group   workbench.RuleGroup
	}
	routes, err := scanRouterRows(tx, `SELECT profile_id,rule_group FROM router_routing_rule_groups
		WHERE JSON_CONTAINS(JSON_EXTRACT(rule_group,'$.rules[*].action'),JSON_QUOTE(?))`, func(row routerScanner) (r routeGroup, err error) {
		var data []byte
		if err = row.Scan(&r.profile, &data); err == nil {
			err = json.Unmarshal(data, &r.group)
		}
		return
	}, "node:"+id)
	if err != nil {
		return err
	}
	for _, item := range routes {
		rules := []workbench.Rule{}
		for _, rule := range item.group.Rules {
			if rule.Action != "node:"+id {
				rules = append(rules, rule)
			}
		}
		item.group.Rules = rules
		data, err := json.Marshal(item.group)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE router_routing_rule_groups SET rule_group=? WHERE profile_id=? AND id=?", data, item.profile, item.group.ID); err != nil {
			return err
		}
	}
	return nil
}

func RouterGeoSources() ([]workbench.GeoSource, error) {
	return scanRouterRows(db, "SELECT source_json FROM router_geo_sources ORDER BY name,id", scanRouterJSON[workbench.GeoSource])
}

func RouterGeoSource(id string) (workbench.GeoSource, error) {
	return scanRouterJSON[workbench.GeoSource](db.QueryRow("SELECT source_json FROM router_geo_sources WHERE id=?", id))
}

func SaveRouterGeoSource(source workbench.GeoSource) error {
	data, err := json.Marshal(source)
	if err != nil {
		return err
	}
	_, err = db.Exec("INSERT INTO router_geo_sources (id,name,source_json) VALUES (?,?,?) ON DUPLICATE KEY UPDATE name=VALUES(name),source_json=VALUES(source_json)",
		source.ID, source.Name, data)
	return err
}

func DeleteRouterGeoSource(id string) error {
	return routerWrite(func(tx *sql.Tx, _ string) error {
		result, err := tx.Exec("DELETE FROM router_geo_sources WHERE id=?", id)
		if err := routerDeleted(result, err); err != nil {
			return err
		}
		_, err = tx.Exec("UPDATE router_profiles SET geo_source_id=NULL,updated_at=? WHERE geo_source_id=?", time.Now().UTC().Format(time.RFC3339Nano), id)
		return err
	})
}

func RouterPanelNodes() ([]model.Node, error) {
	return scanRouterRows(db, `SELECT id,node_server_id,node_sub_id,node_type_id,name,domain,port,external_port
		FROM node ORDER BY priority DESC,create_time DESC,id`, func(row routerScanner) (n model.Node, err error) {
		err = row.Scan(&n.Id, &n.NodeServerId, &n.NodeSubId, &n.NodeTypeId, &n.Name, &n.Domain, &n.Port, &n.ExternalPort)
		return
	})
}

func RouterServerNames() (map[uint]string, error) {
	type name struct {
		id   uint
		text string
	}
	names, err := scanRouterRows(db, "SELECT id,name FROM node_server", func(row routerScanner) (n name, err error) {
		err = row.Scan(&n.id, &n.text)
		return
	})
	result := make(map[uint]string, len(names))
	for _, n := range names {
		result[n.id] = n.text
	}
	return result, err
}
