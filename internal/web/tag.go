// GoToSocial
// Copyright (C) GoToSocial Authors admin@gotosocial.org
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package web

import (
	"net/http"

	"code.superseriousbusiness.org/gopkg/httputil"
	apimodel "code.superseriousbusiness.org/gotosocial/internal/api/model"
	apiutil "code.superseriousbusiness.org/gotosocial/internal/api/util"
	"code.superseriousbusiness.org/gotosocial/internal/paging"
	"code.superseriousbusiness.org/gotosocial/internal/templates"
	"code.superseriousbusiness.org/gotosocial/internal/typeutils"
)

func (m *Module) tagGETHandler(c *httputil.Context) {
	// We'll need the instance later, and we can also use it
	// before then to make it easier to return a web error.
	instance, errWithCode := m.processor.InstanceGetV1(c)
	if errWithCode != nil {
		apiutil.WebErrorHandler(c, m.templates, errWithCode)
		return
	}

	// We only serve text/html at this endpoint.
	if _, errWithCode := apiutil.NegotiateAccept(c, apiutil.TextHTML); errWithCode != nil {
		apiutil.WebErrorHandler(c, m.templates, errWithCode)
		return
	}

	tagName, errWithCode := apiutil.ParseTagName(c.PathValue(apiutil.TagNameKey))
	if errWithCode != nil {
		apiutil.WebErrorHandler(c, m.templates, errWithCode)
		return
	}

	// Check if paging.
	const limit = 20
	maxStatusID := apiutil.ParseMaxID(c.Query(apiutil.MaxIDKey), "")
	doPaging := (maxStatusID != "")

	// Get page of statuses with given parameters.
	var statusResp *apimodel.PageableResponse
	statusResp, errWithCode := m.processor.Timeline().TagTimelineGetWeb(c,
		tagName,
		&paging.Page{Max: paging.MaxID(maxStatusID), Limit: limit},
		"",    // accountID
	)
	if errWithCode != nil {
		apiutil.WebErrorHandler(c, m.templates, errWithCode)
		return
	}

	// Pass to template renderer.
	m.templates.RenderPage(c,
		http.StatusOK,
		templates.WebPage{
			Template: "tag.tmpl",
			Stylesheets: []string{
				cssFA,
				cssStatus,
				cssThread,
				cssTag,
			},
			Javascript: []templates.JavascriptEntry{
				{
					Src:   jsFrontend,
					Async: true,
					Defer: true,
				},
				{
					Bottom: true,
					Src:    jsFrontendPrerender,
				},
			},
			Extra: map[string]any{
				"tagName":          tagName,
				"instance":         instance,
				"ogMeta":           typeutils.OpenGraphBase(instance),
				"statuses":         statusResp.Items,
				"statuses_next":    statusResp.NextLink,
				"show_back_to_top": doPaging,
			},
		},
	)
}
