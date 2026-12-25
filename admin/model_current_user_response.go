// Code based on the AtlasAPI V2 OpenAPI file

package admin

// CurrentUserResponse Identity of the MongoDB Cloud user that this request is authenticated as.
type CurrentUserResponse struct {
	// First and last name of the MongoDB Cloud user. Omitted when the user has neither.
	// Read only field.
	DisplayName *string `json:"displayName,omitempty"`
	// Primary email address of the MongoDB Cloud user. Omitted when the user has none.
	// Read only field.
	Email *string `json:"email,omitempty"`
	// First name of the MongoDB Cloud user. Omitted when the user has none.
	// Read only field.
	FirstName *string `json:"firstName,omitempty"`
	// Last name of the MongoDB Cloud user. Omitted when the user has none.
	// Read only field.
	LastName *string `json:"lastName,omitempty"`
	// Subject identifier of the MongoDB Cloud user. Matches the `sub` claim in access tokens issued to this user.
	// Read only field.
	Sub string `json:"sub"`
	// Unique 24-hexadecimal digit string that identifies the MongoDB Cloud user. Use this value wherever the API accepts a `{userId}` path parameter.
	// Read only field.
	UserId string `json:"userId"`
	// Username of the MongoDB Cloud user.
	// Read only field.
	Username string `json:"username"`
	// NullFields is an internal field that is never sent as part of the payload (see the `json:"-"` tag below).
	// It holds a list of field names (e.g. "FieldName") to send as an explicit JSON null instead of their actual value.
	NullFields []string `json:"-"`
}

// MarshalJSON honors NullFields. It needs a value receiver: nested struct
// values aren't addressable in marshalWithNullFields.
func (o CurrentUserResponse) MarshalJSON() ([]byte, error) {
	type noMethod CurrentUserResponse
	return marshalWithNullFields(noMethod(o), o.NullFields)
}

// NewCurrentUserResponse instantiates a new CurrentUserResponse object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCurrentUserResponse(sub string, userId string, username string) *CurrentUserResponse {
	this := CurrentUserResponse{}
	this.Sub = sub
	this.UserId = userId
	this.Username = username
	return &this
}

// NewCurrentUserResponseWithDefaults instantiates a new CurrentUserResponse object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCurrentUserResponseWithDefaults() *CurrentUserResponse {
	this := CurrentUserResponse{}
	return &this
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise
func (o *CurrentUserResponse) GetDisplayName() string {
	if o == nil || IsNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CurrentUserResponse) GetDisplayNameOk() (*string, bool) {
	if o == nil || IsNil(o.DisplayName) {
		return nil, false
	}

	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *CurrentUserResponse) HasDisplayName() bool {
	if o != nil && !IsNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *CurrentUserResponse) SetDisplayName(v string) {
	o.DisplayName = &v
	o.NullFields = removeNullField(o.NullFields, "DisplayName")
}

// SetDisplayNameNil sets DisplayName to an explicit JSON null when marshaled.
func (o *CurrentUserResponse) SetDisplayNameNil() {
	o.DisplayName = nil
	o.NullFields = addNullField(o.NullFields, "DisplayName")
}

// GetEmail returns the Email field value if set, zero value otherwise
func (o *CurrentUserResponse) GetEmail() string {
	if o == nil || IsNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// GetEmailOk returns a tuple with the Email field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CurrentUserResponse) GetEmailOk() (*string, bool) {
	if o == nil || IsNil(o.Email) {
		return nil, false
	}

	return o.Email, true
}

// HasEmail returns a boolean if a field has been set.
func (o *CurrentUserResponse) HasEmail() bool {
	if o != nil && !IsNil(o.Email) {
		return true
	}

	return false
}

// SetEmail gets a reference to the given string and assigns it to the Email field.
func (o *CurrentUserResponse) SetEmail(v string) {
	o.Email = &v
	o.NullFields = removeNullField(o.NullFields, "Email")
}

// SetEmailNil sets Email to an explicit JSON null when marshaled.
func (o *CurrentUserResponse) SetEmailNil() {
	o.Email = nil
	o.NullFields = addNullField(o.NullFields, "Email")
}

// GetFirstName returns the FirstName field value if set, zero value otherwise
func (o *CurrentUserResponse) GetFirstName() string {
	if o == nil || IsNil(o.FirstName) {
		var ret string
		return ret
	}
	return *o.FirstName
}

// GetFirstNameOk returns a tuple with the FirstName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CurrentUserResponse) GetFirstNameOk() (*string, bool) {
	if o == nil || IsNil(o.FirstName) {
		return nil, false
	}

	return o.FirstName, true
}

// HasFirstName returns a boolean if a field has been set.
func (o *CurrentUserResponse) HasFirstName() bool {
	if o != nil && !IsNil(o.FirstName) {
		return true
	}

	return false
}

// SetFirstName gets a reference to the given string and assigns it to the FirstName field.
func (o *CurrentUserResponse) SetFirstName(v string) {
	o.FirstName = &v
	o.NullFields = removeNullField(o.NullFields, "FirstName")
}

// SetFirstNameNil sets FirstName to an explicit JSON null when marshaled.
func (o *CurrentUserResponse) SetFirstNameNil() {
	o.FirstName = nil
	o.NullFields = addNullField(o.NullFields, "FirstName")
}

// GetLastName returns the LastName field value if set, zero value otherwise
func (o *CurrentUserResponse) GetLastName() string {
	if o == nil || IsNil(o.LastName) {
		var ret string
		return ret
	}
	return *o.LastName
}

// GetLastNameOk returns a tuple with the LastName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CurrentUserResponse) GetLastNameOk() (*string, bool) {
	if o == nil || IsNil(o.LastName) {
		return nil, false
	}

	return o.LastName, true
}

// HasLastName returns a boolean if a field has been set.
func (o *CurrentUserResponse) HasLastName() bool {
	if o != nil && !IsNil(o.LastName) {
		return true
	}

	return false
}

// SetLastName gets a reference to the given string and assigns it to the LastName field.
func (o *CurrentUserResponse) SetLastName(v string) {
	o.LastName = &v
	o.NullFields = removeNullField(o.NullFields, "LastName")
}

// SetLastNameNil sets LastName to an explicit JSON null when marshaled.
func (o *CurrentUserResponse) SetLastNameNil() {
	o.LastName = nil
	o.NullFields = addNullField(o.NullFields, "LastName")
}

// GetSub returns the Sub field value
func (o *CurrentUserResponse) GetSub() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Sub
}

// GetSubOk returns a tuple with the Sub field value
// and a boolean to check if the value has been set.
func (o *CurrentUserResponse) GetSubOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Sub, true
}

// SetSub sets field value
func (o *CurrentUserResponse) SetSub(v string) {
	o.Sub = v
}

// GetUserId returns the UserId field value
func (o *CurrentUserResponse) GetUserId() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.UserId
}

// GetUserIdOk returns a tuple with the UserId field value
// and a boolean to check if the value has been set.
func (o *CurrentUserResponse) GetUserIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UserId, true
}

// SetUserId sets field value
func (o *CurrentUserResponse) SetUserId(v string) {
	o.UserId = v
}

// GetUsername returns the Username field value
func (o *CurrentUserResponse) GetUsername() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Username
}

// GetUsernameOk returns a tuple with the Username field value
// and a boolean to check if the value has been set.
func (o *CurrentUserResponse) GetUsernameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Username, true
}

// SetUsername sets field value
func (o *CurrentUserResponse) SetUsername(v string) {
	o.Username = v
}
