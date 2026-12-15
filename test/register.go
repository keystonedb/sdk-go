package main

import (
	"github.com/keystonedb/sdk-go/test/requirements"
	"github.com/keystonedb/sdk-go/test/requirements/aggregates"
	"github.com/keystonedb/sdk-go/test/requirements/akv"
	"github.com/keystonedb/sdk-go/test/requirements/akv_timeline"
	"github.com/keystonedb/sdk-go/test/requirements/akvw"
	"github.com/keystonedb/sdk-go/test/requirements/aliases"
	"github.com/keystonedb/sdk-go/test/requirements/child_entities"
	"github.com/keystonedb/sdk-go/test/requirements/cru"
	"github.com/keystonedb/sdk-go/test/requirements/daily"
	"github.com/keystonedb/sdk-go/test/requirements/datatypes"
	"github.com/keystonedb/sdk-go/test/requirements/destroy"
	"github.com/keystonedb/sdk-go/test/requirements/document"
	"github.com/keystonedb/sdk-go/test/requirements/dynamic_entity"
	"github.com/keystonedb/sdk-go/test/requirements/dynamic_properties"
	"github.com/keystonedb/sdk-go/test/requirements/dynamic_record"
	"github.com/keystonedb/sdk-go/test/requirements/embedded"
	"github.com/keystonedb/sdk-go/test/requirements/entity_state"
	"github.com/keystonedb/sdk-go/test/requirements/enums"
	"github.com/keystonedb/sdk-go/test/requirements/events"
	"github.com/keystonedb/sdk-go/test/requirements/events_actor"
	"github.com/keystonedb/sdk-go/test/requirements/exists"
	"github.com/keystonedb/sdk-go/test/requirements/feed"
	"github.com/keystonedb/sdk-go/test/requirements/find"
	"github.com/keystonedb/sdk-go/test/requirements/grandchildren"
	"github.com/keystonedb/sdk-go/test/requirements/group_count"
	"github.com/keystonedb/sdk-go/test/requirements/hashed_id"
	"github.com/keystonedb/sdk-go/test/requirements/iid"
	"github.com/keystonedb/sdk-go/test/requirements/immutable"
	"github.com/keystonedb/sdk-go/test/requirements/interval"
	"github.com/keystonedb/sdk-go/test/requirements/labels"
	"github.com/keystonedb/sdk-go/test/requirements/logging"
	"github.com/keystonedb/sdk-go/test/requirements/logs_actor"
	"github.com/keystonedb/sdk-go/test/requirements/lookup"
	"github.com/keystonedb/sdk-go/test/requirements/lookup_actor"
	"github.com/keystonedb/sdk-go/test/requirements/nested_children"
	"github.com/keystonedb/sdk-go/test/requirements/nested_property_loading"
	"github.com/keystonedb/sdk-go/test/requirements/nested_structs"
	"github.com/keystonedb/sdk-go/test/requirements/objects"
	"github.com/keystonedb/sdk-go/test/requirements/pii"
	"github.com/keystonedb/sdk-go/test/requirements/prewrite"
	"github.com/keystonedb/sdk-go/test/requirements/query"
	"github.com/keystonedb/sdk-go/test/requirements/relationships"
	"github.com/keystonedb/sdk-go/test/requirements/remote"
	"github.com/keystonedb/sdk-go/test/requirements/sensor"
	"github.com/keystonedb/sdk-go/test/requirements/setfalse"
	"github.com/keystonedb/sdk-go/test/requirements/shared_views"
	"github.com/keystonedb/sdk-go/test/requirements/snapshot"
	"github.com/keystonedb/sdk-go/test/requirements/squid"
	"github.com/keystonedb/sdk-go/test/requirements/stats"
	"github.com/keystonedb/sdk-go/test/requirements/status"
	"github.com/keystonedb/sdk-go/test/requirements/stringset"
	"github.com/keystonedb/sdk-go/test/requirements/timeseries"
	"github.com/keystonedb/sdk-go/test/requirements/touch_index"
	"github.com/keystonedb/sdk-go/test/requirements/translations"
	"github.com/keystonedb/sdk-go/test/requirements/unique_id"
	"github.com/keystonedb/sdk-go/test/requirements/watcher"
	"os"
)

var reqs []requirements.Requirement

func init() {
	reqs = append(reqs, &aliases.Requirement{}, &aliases.DestructionRequirement{})
	//reqs = append(reqs, &requirements.DummyRequirement{})
	reqs = append(reqs, &akv.Requirement{})
	reqs = append(reqs, &akvw.Requirement{})
	reqs = append(reqs, &feed.Requirement{})
	reqs = append(reqs, &feed.SummaryRequirement{})
	reqs = append(reqs, &cru.Requirement{})
	reqs = append(reqs, &touch_index.Requirement{})
	reqs = append(reqs, &dynamic_properties.Requirement{})
	reqs = append(reqs, &dynamic_entity.Requirement{})
	reqs = append(reqs, &dynamic_record.Requirement{})
	reqs = append(reqs, &document.Requirement{})
	reqs = append(reqs, &unique_id.Requirement{})
	reqs = append(reqs, &sensor.Requirement{})
	if origin := os.Getenv("KS_SENSOR_TEST_ORIGIN"); origin != "" {
		reqs = append(reqs, &sensor.LiveRequirement{Origin: origin})
	}
	reqs = append(reqs, &labels.Requirement{})
	reqs = append(reqs, &logging.Requirement{})
	reqs = append(reqs, &logs_actor.Requirement{})
	reqs = append(reqs, &child_entities.Requirement{})
	reqs = append(reqs, &grandchildren.Requirement{})
	reqs = append(reqs, &events.Requirement{})
	reqs = append(reqs, &events_actor.Requirement{})
	reqs = append(reqs, &daily.Requirement{})
	reqs = append(reqs, &stats.Requirement{})
	reqs = append(reqs, &immutable.Requirement{})
	reqs = append(reqs, &lookup.Requirement{})
	reqs = append(reqs, &lookup_actor.Requirement{})
	reqs = append(reqs, &relationships.Requirement{})
	reqs = append(reqs, &query.Requirement{})
	reqs = append(reqs, &aggregates.Requirement{})
	reqs = append(reqs, &datatypes.Requirement{})
	reqs = append(reqs, &interval.Requirement{})
	reqs = append(reqs, &timeseries.Requirement{})
	reqs = append(reqs, &setfalse.Requirement{})
	reqs = append(reqs, &shared_views.Requirement{})
	reqs = append(reqs, &stringset.Requirement{})
	reqs = append(reqs, &prewrite.Requirement{})
	reqs = append(reqs, &objects.Requirement{})
	reqs = append(reqs, &remote.Requirement{})
	reqs = append(reqs, &nested_children.Requirement{})
	reqs = append(reqs, &nested_structs.Requirement{})
	reqs = append(reqs, &nested_property_loading.Requirement{})
	reqs = append(reqs, &embedded.Requirement{})
	reqs = append(reqs, &pii.Requirement{})
	//reqs = append(reqs, &ratelimit.Requirement{})
	reqs = append(reqs, &iid.Requirement{})
	reqs = append(reqs, &watcher.Requirement{})
	reqs = append(reqs, &exists.Requirement{})
	reqs = append(reqs, &destroy.Requirement{})
	reqs = append(reqs, &group_count.Requirement{})
	reqs = append(reqs, &hashed_id.Requirement{})
	//reqs = append(reqs, &event_stream.Requirement{})
	//reqs = append(reqs, &tasks.Requirement{})
	reqs = append(reqs, &translations.Requirement{})
	reqs = append(reqs, &squid.Requirement{})
	reqs = append(reqs, &snapshot.Requirement{})
	reqs = append(reqs, &status.Requirement{})
	reqs = append(reqs, &entity_state.Requirement{})
	reqs = append(reqs, &find.Requirement{})
	reqs = append(reqs, &enums.Requirement{})
	reqs = append(reqs, &akv_timeline.Requirement{})
	//reqs = append(reqs, &relay.Requirement{})

	if false {
		reqs = []requirements.Requirement{}
		reqs = append(reqs, &query.Requirement{})
		//reqs = append(reqs, &akv_timeline.Requirement{})
		//reqs = append(reqs, &tasks.Requirement{})
	}
}
