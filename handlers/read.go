/*
Chronokeep Remote - Remote Tag Read API
Copyright (C) 2026 James Sentinella

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package handlers

import (
	"chronokeep/remote/types"
	"errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v5"
)

func (h Handler) GetReads(c *echo.Context) error {
	// Get Key from Authorization Header
	k, err := retrieveKey(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Error Getting Key From Authorization Header", err)
	}
	if k == nil {
		return getAPIError(c, http.StatusUnauthorized, "Key Not Provided in Authorization Header", nil)
	}
	var request types.GetReadsRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	mkey, err := getKeyAndAccount(*k)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key/Account", err)
	}
	if mkey == nil || mkey.Key == nil || mkey.Account == nil {
		return getAPIError(c, http.StatusUnauthorized, "Key/Account Not Found", nil)
	}
	// Check for expired key
	if mkey.Key.Expired() {
		return getAPIError(c, http.StatusUnauthorized, "Expired Key", nil)
	}
	reads, err := database.GetReads(mkey.Account.Identifier, request.ReaderName, request.Start, request.End)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Reads", err)
	}
	note, err := database.GetNotification(mkey.Account.Identifier, request.ReaderName)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Notification", err)
	}
	return c.JSON(http.StatusOK, types.GetReadsResponse{
		Count: int64(len(reads)),
		Reads: reads,
		Note:  note,
	})
}

func (h Handler) AddReads(c *echo.Context) error {
	// Get Key from Authorization Header
	k, err := retrieveKey(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Error Getting Key From Authorization Header", err)
	}
	if k == nil {
		return getAPIError(c, http.StatusUnauthorized, "Key Not Provided in Authorization Header", nil)
	}
	// bind the request to validate it
	var request types.UploadReadsRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	// check if key exists
	mkey, err := getKeyAndAccount(*k)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key/Account", err)
	}
	// check if we have return values for everything
	if mkey == nil || mkey.Key == nil || mkey.Account == nil {
		return getAPIError(c, http.StatusUnauthorized, "Key/Account Not Found", nil)
	}
	// check for expired key
	if mkey.Key.Expired() {
		return getAPIError(c, http.StatusUnauthorized, "Expired Key", nil)
	}
	// Only write keys can send reader data; delete keys are for removing reads, not for readers.
	if msg, err := writeKeyError(mkey.Key); err != nil {
		return getAPIError(c, http.StatusUnauthorized, msg, err)
	}
	// validate read data
	upload := make([]types.Read, 0)
	for _, r := range request.Reads {
		if err := r.Validate(h.validate); err == nil {
			upload = append(upload, r)
		}
	}
	// update reads
	uploaded, err := database.AddReads(mkey.Key.Value, upload)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Adding Keys to Database", err)
	}
	return c.JSON(http.StatusOK, types.UploadReadsResponse{
		Count: int64(len(uploaded)),
	})
}

func (h Handler) DeleteReads(c *echo.Context) error {
	// Get Key from Authorization Header
	k, err := retrieveKey(c.Request())
	if err != nil {
		return getAPIError(c, http.StatusUnauthorized, "Error Getting Key From Authorization Header", err)
	}
	if k == nil {
		return getAPIError(c, http.StatusUnauthorized, "Key Not Provided in Authorization Header", nil)
	}
	// bind the request to validate it
	var request types.DeleteReadsRequest
	if err := c.Bind(&request); err != nil {
		return getAPIError(c, http.StatusBadRequest, "Invalid Request Body", err)
	}
	// check if key exists
	mkey, err := getKeyAndAccount(*k)
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Retrieving Key/Account", err)
	}
	//delKey, err := database.GetKey(request.ReaderName)
	// check if we have return values for everything
	if mkey == nil || mkey.Key == nil || mkey.Account == nil {
		return getAPIError(c, http.StatusUnauthorized, "Key/Account Not Found", nil)
	}
	// check for expired key
	if mkey.Key.Expired() {
		return getAPIError(c, http.StatusUnauthorized, "Expired Key", nil)
	}
	if mkey.Key.Type != "delete" {
		return getAPIError(c, http.StatusUnauthorized, "Unauthorized", errors.New("attempt to delete with read/write key"))
	}
	if request.Start != nil && request.End != nil && *request.End < *request.Start {
		return getAPIError(c, http.StatusBadRequest, "End Before Start", errors.New("end is before start"))
	}
	// delete reads between start and end, up to end, from start on, or all of them
	var count int64
	if request.Start != nil && request.End != nil {
		count, err = database.DeleteReaderReads(mkey.Account.Identifier, request.ReaderName, *request.Start, *request.End)
	} else if request.Start != nil {
		count, err = database.DeleteReaderReadsAfter(mkey.Account.Identifier, request.ReaderName, *request.Start)
	} else if request.End != nil {
		count, err = database.DeleteReaderReadsBefore(mkey.Account.Identifier, request.ReaderName, *request.End)
	} else {
		count, err = database.DeleteReaderReadsBetween(mkey.Account.Identifier, request.ReaderName)
	}
	if err != nil {
		return getAPIError(c, http.StatusInternalServerError, "Error Deleting Reads", fmt.Errorf("delete returned error: %v", err))
	}
	return c.JSON(http.StatusOK, types.UploadReadsResponse{
		Count: count,
	})
}

