package gps

import (
	"encoding/json"
	"time"

	"github.com/adrianmo/go-nmea"
)

type GSVT struct {
	TotalMessages   int64          `json:"TotalMessages"`   // TotalMessages
	MessageNumber   int64          `json:"MessageNumber"`   // MessageNumber
	NumberSVsInView int64          `json:"NumberSVsInView"` // NumberSVsInView
	Info            []nmea.GSVInfo `json:"Info"`            // Info
}

type VTGT struct {
	TrueTrack        float64 `json:"TrueTrack"`        // TrueTrack
	MagneticTrack    float64 `json:"MagneticTrack"`    // MagneticTrack
	GroundSpeedKnots float64 `json:"GroundSpeedKnots"` // GroundSpeedKnots
	GroundSpeedKPH   float64 `json:"GroundSpeedKPH"`   // GroundSpeedKPH
}

type GSAT struct {
	Mode    string   `json:"Mode"`    // The selection mode.
	FixType string   `json:"FixType"` // The fix type.
	SV      []string `json:"SV"`      // List of satellite PRNs used for this fix.
	PDOP    float64  `json:"PDOP"`    // Dilution of precision.
	HDOP    float64  `json:"HDOP"`    // Horizontal dilution of precision.
	VDOP    float64  `json:"VDOP"`    // Vertical dilution of precision.
}

type GGAT struct {
	Time          nmea.Time `json:"Time"`          // Time Stamp
	Latitude      float64   `json:"Latitude"`      // Latitude.
	Longitude     float64   `json:"Longitude"`     // Longitude.
	FixQuality    string    `json:"FixQuality"`    // Quality of fix.
	NumSatellites int64     `json:"NumSatellites"` // Number of satellites in use.
	HDOP          float64   `json:"HDOP"`          // Horizontal dilution of precision.
	Altitude      float64   `json:"Altitude"`      // Altitude.
	Separation    float64   `json:"Separation"`    // Geoidal separation
	DGPSAge       string    `json:"DGPSAge"`       // Age of differential GPD data.
	DGPSId        string    `json:"DGPSId"`        // DGPS reference station ID.
}

type RMCT struct {
	Time      nmea.Time `json:"Time"`      // Time Stamp
	Validity  string    `json:"Validity"`  // validity - A-ok, V-invalid
	Latitude  float64   `json:"Latitude"`  // Latitude
	Longitude float64   `json:"Longitude"` // Longitude
	Speed     float64   `json:"Speed"`     // Speed in knots
	Course    float64   `json:"Course"`    // True course
	Date      nmea.Date `json:"Date"`      // Date
	Variation float64   `json:"Variation"` // Magnetic variation
}

func resoToMap(data string) (string, string) {
	//fmt.Println("resoToMap:", data)
	s, err := nmea.Parse(data)
	if err != nil {
		return "", "parse err"
	}
	switch s.DataType() {
	case nmea.TypeGSV:
		m := s.(nmea.GSV)
		u := GSVT{}
		u.TotalMessages = m.TotalMessages
		u.MessageNumber = m.MessageNumber
		u.NumberSVsInView = m.NumberSVsInView
		u.Info = m.Info
		ubytes, err := json.Marshal(u)
		if err == nil {
			return nmea.TypeGSV, string(ubytes)
		}
	case nmea.TypeVTG:
		m := s.(nmea.VTG)
		u := VTGT{}
		u.TrueTrack = m.TrueTrack
		u.MagneticTrack = m.MagneticTrack
		u.GroundSpeedKnots = m.GroundSpeedKnots
		u.GroundSpeedKPH = m.GroundSpeedKPH
		ubytes, err := json.Marshal(u)
		if err == nil {
			return nmea.TypeVTG, string(ubytes)
		}
	case nmea.TypeGSA:
		m := s.(nmea.GSA)
		u := GSAT{}
		u.Mode = m.Mode
		u.FixType = m.FixType
		u.SV = m.SV
		u.PDOP = m.PDOP
		u.HDOP = m.HDOP
		u.VDOP = m.VDOP
		ubytes, err := json.Marshal(u)
		if err == nil {
			return nmea.TypeGSA, string(ubytes)
		}
	case nmea.TypeGGA:
		m := s.(nmea.GGA)
		u := GGAT{}
		u.Time = m.Time
		u.Latitude = m.Latitude
		u.Longitude = m.Longitude
		u.FixQuality = m.FixQuality
		u.NumSatellites = m.NumSatellites
		u.HDOP = m.HDOP
		u.Altitude = m.Altitude
		u.Separation = m.Separation
		u.DGPSAge = m.DGPSAge
		u.DGPSId = m.DGPSId
		ubytes, err := json.Marshal(u)
		if err == nil {
			return nmea.TypeGGA, string(ubytes)
		}
	case nmea.TypeRMC:
		m := s.(nmea.RMC)
		u := RMCT{}
		u.Time = m.Time
		u.Validity = m.Validity
		u.Latitude = m.Latitude
		u.Longitude = m.Longitude
		u.Speed = m.Speed
		u.Course = m.Course
		u.Date = m.Date
		u.Variation = m.Variation
		ubytes, err := json.Marshal(u)
		if err == nil {
			return nmea.TypeRMC, string(ubytes)
		}
	}
	return "", "not found"
}

func (g *gps_control) resoData(data string) {
	//fmt.Println("resoToMap:", data)
	s, err := nmea.Parse(data)
	if err != nil {
		return
	}
	switch s.DataType() {
	case nmea.TypeVTG:
		m := s.(nmea.VTG)
		u_vtg := VTGT{}
		u_vtg.TrueTrack = m.TrueTrack
		u_vtg.MagneticTrack = m.MagneticTrack
		u_vtg.GroundSpeedKnots = m.GroundSpeedKnots
		u_vtg.GroundSpeedKPH = m.GroundSpeedKPH
		if u_vtg != g.vtg {
			g.mx.Lock()
			g.vtg = u_vtg
			g.last_upload = time.Now()
			g.mx.Unlock()
		}
	case nmea.TypeGGA:
		m := s.(nmea.GGA)
		u_gga := GGAT{}
		u_gga.Time = m.Time
		u_gga.Latitude = m.Latitude
		u_gga.Longitude = m.Longitude
		u_gga.FixQuality = m.FixQuality
		u_gga.NumSatellites = m.NumSatellites
		u_gga.HDOP = m.HDOP
		u_gga.Altitude = m.Altitude
		u_gga.Separation = m.Separation
		u_gga.DGPSAge = m.DGPSAge
		u_gga.DGPSId = m.DGPSId
		if u_gga != g.gga {
			g.mx.Lock()
			g.gga = u_gga
			g.last_upload = time.Now()

			//add by xieqiming 20220328
			l := handler.ggaRing.Length()
			if l > maxggaLen {
				handler.ggaRing.Remove()
			}
			handler.ggaRing.Add(u_gga)
			//end

			g.mx.Unlock()
		}
	case nmea.TypeRMC:
		m := s.(nmea.RMC)
		u_rmc := RMCT{}
		u_rmc.Time = m.Time
		u_rmc.Validity = m.Validity
		u_rmc.Latitude = m.Latitude
		u_rmc.Longitude = m.Longitude
		u_rmc.Speed = m.Speed
		u_rmc.Course = m.Course
		u_rmc.Date = m.Date
		u_rmc.Variation = m.Variation
		if u_rmc != g.rmc {
			g.mx.Lock()
			g.rmc = u_rmc
			g.last_upload = time.Now()
			g.mx.Unlock()
		}
	}

}
