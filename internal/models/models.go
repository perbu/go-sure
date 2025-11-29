package models

import "time"

// DeviceType represents the type of Sure Petcare device
type DeviceType int

const (
	DeviceTypeHub                    DeviceType = 1
	DeviceTypeRepeater               DeviceType = 2
	DeviceTypePetDoorConnect         DeviceType = 3
	DeviceTypeMicrochipFeeder        DeviceType = 4
	DeviceTypeCatFlapConnect         DeviceType = 6
	DeviceTypeFelaquaConnect         DeviceType = 8
	DeviceTypeDualscanCatFlapConnect DeviceType = 9
)

func (d DeviceType) String() string {
	switch d {
	case DeviceTypeHub:
		return "Hub"
	case DeviceTypeRepeater:
		return "Repeater"
	case DeviceTypePetDoorConnect:
		return "Pet Door Connect"
	case DeviceTypeMicrochipFeeder:
		return "Microchip Pet Feeder"
	case DeviceTypeCatFlapConnect:
		return "Cat Flap Connect"
	case DeviceTypeFelaquaConnect:
		return "Felaqua Connect"
	case DeviceTypeDualscanCatFlapConnect:
		return "Dualscan Cat Flap Connect"
	default:
		return "Unknown"
	}
}

// LockMode represents the lock state of a pet door
type LockMode int

const (
	LockModeNone LockMode = 0 // Pets can enter and leave
	LockModeIn   LockMode = 1 // Pets can enter but not leave
	LockModeOut  LockMode = 2 // Pets can leave but not enter
	LockModeBoth LockMode = 3 // Pets cannot enter or leave (fully locked)
)

func (l LockMode) String() string {
	switch l {
	case LockModeNone:
		return "Unlocked"
	case LockModeIn:
		return "In Only"
	case LockModeOut:
		return "Out Only"
	case LockModeBoth:
		return "Locked"
	default:
		return "Unknown"
	}
}

// PetPositionWhere represents where a pet is located
type PetPositionWhere int

const (
	PetPositionInside  PetPositionWhere = 1
	PetPositionOutside PetPositionWhere = 2
)

func (p PetPositionWhere) String() string {
	switch p {
	case PetPositionInside:
		return "Inside"
	case PetPositionOutside:
		return "Outside"
	default:
		return "Unknown"
	}
}

// Device represents a Sure Petcare device
type Device struct {
	ID              int            `json:"id"`
	ParentDeviceID  *int           `json:"parent_device_id,omitempty"`
	ProductID       int            `json:"product_id"`
	HouseholdID     *int           `json:"household_id,omitempty"`
	Name            string         `json:"name,omitempty"`
	SerialNumber    string         `json:"serial_number,omitempty"`
	MacAddress      string         `json:"mac_address,omitempty"`
	Version         int            `json:"version"`
	CreatedAt       *time.Time     `json:"created_at,omitempty"`
	UpdatedAt       *time.Time     `json:"updated_at,omitempty"`
	Control         *DeviceControl `json:"control,omitempty"`
	Status          *DeviceStatus  `json:"status,omitempty"`
	Children        []Device       `json:"children,omitempty"`
}

// DeviceControl represents control settings for a device
type DeviceControl struct {
	Curfew      interface{} `json:"curfew,omitempty"` // Can be Curfew or []Curfew
	FastPolling *bool       `json:"fast_polling,omitempty"`
	Locking     *int        `json:"locking,omitempty"`
	LEDMode     *int        `json:"led_mode,omitempty"`
	PairingMode *int        `json:"pairing_mode,omitempty"`
}

// DeviceStatus represents status information for a device
type DeviceStatus struct {
	LED     *LEDStatus     `json:"led,omitempty"`
	Locking *LockingStatus `json:"locking,omitempty"`
	Online  *bool          `json:"online,omitempty"`
	Battery *float64       `json:"battery,omitempty"`
	Signal  *SignalStatus  `json:"signal,omitempty"`
}

// LEDStatus represents LED status
type LEDStatus struct {
	Mode      *int `json:"mode,omitempty"`
	Brightness *int `json:"brightness,omitempty"`
}

// LockingStatus represents locking status
type LockingStatus struct {
	Mode *int `json:"mode,omitempty"`
}

// SignalStatus represents signal strength
type SignalStatus struct {
	DeviceRSSI  *float64 `json:"device_rssi,omitempty"`
	HubRSSI     *float64 `json:"hub_rssi,omitempty"`
}

// Curfew represents curfew settings
type Curfew struct {
	Enabled    bool   `json:"enabled"`
	LockTime   string `json:"lock_time,omitempty"`
	UnlockTime string `json:"unlock_time,omitempty"`
}

// Pet represents a pet
type Pet struct {
	ID          int          `json:"id"`
	Name        string       `json:"name,omitempty"`
	Gender      *int         `json:"gender,omitempty"` // 0=female, 1=male
	DateOfBirth *time.Time   `json:"date_of_birth,omitempty"`
	Weight      string       `json:"weight,omitempty"`
	HouseholdID *int         `json:"household_id,omitempty"`
	TagID       *int         `json:"tag_id,omitempty"`
	Version     int          `json:"version"`
	Photo       *Photo       `json:"photo,omitempty"`
	Status      *PetStatus   `json:"status,omitempty"`
	Position    *PetPosition `json:"position,omitempty"`
}

// PetStatus represents the status of a pet
type PetStatus struct {
	Activity *PetPosition `json:"activity,omitempty"`
}

// PetPosition represents a pet's position
type PetPosition struct {
	ID       int               `json:"id"`
	PetID    *int              `json:"pet_id,omitempty"`
	TagID    *int              `json:"tag_id,omitempty"`
	DeviceID *int              `json:"device_id,omitempty"`
	Where    *PetPositionWhere `json:"where,omitempty"`
	Since    *time.Time        `json:"since,omitempty"`
}

// Photo represents a photo
type Photo struct {
	ID        int        `json:"id"`
	Location  string     `json:"location,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// Household represents a household
type Household struct {
	ID         int              `json:"id"`
	Name       string           `json:"name,omitempty"`
	ShareCode  string           `json:"share_code,omitempty"`
	TimezoneID *int             `json:"timezone_id,omitempty"`
	Version    int              `json:"version"`
	CreatedAt  *time.Time       `json:"created_at,omitempty"`
	UpdatedAt  *time.Time       `json:"updated_at,omitempty"`
	Users      []HouseholdUser  `json:"users,omitempty"`
	Pets       []Pet            `json:"pets,omitempty"`
	Timezone   *Timezone        `json:"timezone,omitempty"`
}

// HouseholdUser represents a user in a household
type HouseholdUser struct {
	ID        int        `json:"id"`
	Owner     *bool      `json:"owner,omitempty"`
	Write     *bool      `json:"write,omitempty"`
	User      *User      `json:"user,omitempty"`
	Version   int        `json:"version"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// User represents a user
type User struct {
	ID        int        `json:"id"`
	Name      string     `json:"name,omitempty"`
	Email     string     `json:"email_address,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// Timezone represents timezone information
type Timezone struct {
	ID        int    `json:"id"`
	Name      string `json:"name,omitempty"`
	Timezone  string `json:"timezone,omitempty"`
	UTCOffset int    `json:"utc_offset"`
}

// Tag represents an RFID tag
type Tag struct {
	ID        int        `json:"id"`
	Tag       string     `json:"tag,omitempty"`
	Version   int        `json:"version"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

// Dashboard represents the main dashboard response from /api/me/start
type Dashboard struct {
	Devices    []Device    `json:"devices,omitempty"`
	Households []Household `json:"households,omitempty"`
	Pets       []Pet       `json:"pets,omitempty"`
	Photos     []Photo     `json:"photos,omitempty"`
	Tags       []Tag       `json:"tags,omitempty"`
	User       *User       `json:"user,omitempty"`
}
