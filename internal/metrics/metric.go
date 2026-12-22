package metrics

import "github.com/prometheus/client_golang/prometheus"

type metricSpec struct {
	field string
	name  string
	help  string
}

var specs = []metricSpec{
	{field: "batterySoc", name: "bluetti_battery_state_of_charge_percent", help: "Battery state of charge."},
	{field: "batteryCurrent", name: "bluetti_battery_current_amperes", help: "Battery current."},
	{field: "batteryPower", name: "bluetti_battery_power_watts", help: "Battery power."},
	{field: "batteryVoltage", name: "bluetti_battery_voltage_volts", help: "Battery voltage."},
	{field: "batteryChargingStatus", name: "bluetti_battery_charging_status_code", help: "Raw battery charging status code."},
	{field: "systemOperatingStatus", name: "bluetti_system_operating_status_code", help: "Raw system operating status code."},
	{field: "setCtrlAc", name: "bluetti_ac_output_enabled", help: "Whether AC output is enabled (0 or 1)."},
	{field: "setCtrlDc", name: "bluetti_dc_output_enabled", help: "Whether DC output is enabled (0 or 1)."},
	{field: "powerPvIn", name: "bluetti_pv_input_power_watts", help: "Total photovoltaic input power."},
	{field: "powerGridIn", name: "bluetti_grid_input_power_watts", help: "Total grid input power."},
	{field: "powerAcOut", name: "bluetti_ac_output_power_watts", help: "Total AC output power."},
	{field: "powerDcOut", name: "bluetti_dc_output_power_watts", help: "Total DC output power."},
	{field: "powerInvTotal", name: "bluetti_inverter_total_power_watts", help: "Total inverter output power."},
	{field: "powerTotalLoad", name: "bluetti_total_load_power_watts", help: "Total load power."},
	{field: "activePowerOfL1PhaseInverter", name: "bluetti_inverter_active_power_l1_watts", help: "Active inverter power on phase L1."},
	{field: "pvAcPowerL1", name: "bluetti_pv_ac_power_l1_watts", help: "Photovoltaic AC power on phase L1."},
	{field: "pvDcTotalPower", name: "bluetti_pv_dc_total_power_watts", help: "Total photovoltaic DC power."},
	{field: "gridFrequency", name: "bluetti_grid_frequency_hertz", help: "Grid frequency."},
	{field: "gridVoltageL1", name: "bluetti_grid_voltage_l1_volts", help: "Grid voltage on phase L1."},
	{field: "gridVoltageL2", name: "bluetti_grid_voltage_l2_volts", help: "Grid voltage on phase L2."},
	{field: "gridVoltageL3", name: "bluetti_grid_voltage_l3_volts", help: "Grid voltage on phase L3."},
	{field: "gridCurrentL1", name: "bluetti_grid_current_l1_amperes", help: "Grid current on phase L1."},
	{field: "gridCurrentL2", name: "bluetti_grid_current_l2_amperes", help: "Grid current on phase L2."},
	{field: "gridCurrentL3", name: "bluetti_grid_current_l3_amperes", help: "Grid current on phase L3."},
	{field: "gridPowerL1", name: "bluetti_grid_power_l1_watts", help: "Grid power on phase L1."},
	{field: "gridPowerL2", name: "bluetti_grid_power_l2_watts", help: "Grid power on phase L2."},
	{field: "gridPowerL3", name: "bluetti_grid_power_l3_watts", help: "Grid power on phase L3."},
	{field: "inverterOutputFrequency", name: "bluetti_inverter_output_frequency_hertz", help: "Inverter output frequency."},
	{field: "inverterOutputVoltageL1", name: "bluetti_inverter_output_voltage_l1_volts", help: "Inverter output voltage on phase L1."},
	{field: "inverterOutputVoltageL2", name: "bluetti_inverter_output_voltage_l2_volts", help: "Inverter output voltage on phase L2."},
	{field: "inverterOutputVoltageL3", name: "bluetti_inverter_output_voltage_l3_volts", help: "Inverter output voltage on phase L3."},
	{field: "inverterOutputCurrentL1", name: "bluetti_inverter_output_current_l1_amperes", help: "Inverter output current on phase L1."},
	{field: "inverterOutputCurrentL2", name: "bluetti_inverter_output_current_l2_amperes", help: "Inverter output current on phase L2."},
	{field: "inverterOutputCurrentL3", name: "bluetti_inverter_output_current_l3_amperes", help: "Inverter output current on phase L3."},
	{field: "inverterOutputPowerL1", name: "bluetti_inverter_output_power_l1_watts", help: "Inverter output power on phase L1."},
	{field: "inverterOutputPowerL2", name: "bluetti_inverter_output_power_l2_watts", help: "Inverter output power on phase L2."},
	{field: "inverterOutputPowerL3", name: "bluetti_inverter_output_power_l3_watts", help: "Inverter output power on phase L3."},
	{field: "loadVoltageL1", name: "bluetti_load_voltage_l1_volts", help: "Load voltage on phase L1."},
	{field: "loadVoltageL2", name: "bluetti_load_voltage_l2_volts", help: "Load voltage on phase L2."},
	{field: "loadVoltageL3", name: "bluetti_load_voltage_l3_volts", help: "Load voltage on phase L3."},
	{field: "loadCurrentL1", name: "bluetti_load_current_l1_amperes", help: "Load current on phase L1."},
	{field: "loadCurrentL2", name: "bluetti_load_current_l2_amperes", help: "Load current on phase L2."},
	{field: "loadCurrentL3", name: "bluetti_load_current_l3_amperes", help: "Load current on phase L3."},
	{field: "loadPowerL1", name: "bluetti_load_power_l1_watts", help: "Load power on phase L1."},
	{field: "loadPowerL2", name: "bluetti_load_power_l2_watts", help: "Load power on phase L2."},
	{field: "loadPowerL3", name: "bluetti_load_power_l3_watts", help: "Load power on phase L3."},
}

const (
	discoveredDevicesMetric = "bluetti_exporter_discovered_devices"
	scrapeReportsMetric     = "bluetti_exporter_last_scrape_reports"
	scrapeValuesMetric      = "bluetti_exporter_last_scrape_values"
	scrapeSuccessMetric     = "bluetti_exporter_last_scrape_success"
)

var diagnosticSpecs = []metricSpec{
	{name: discoveredDevicesMetric, help: "Number of devices in the latest successful discovery."},
	{name: scrapeReportsMetric, help: "Number of telemetry reports received during the latest refresh."},
	{name: scrapeValuesMetric, help: "Number of recognized telemetry values during the latest refresh."},
	{name: scrapeSuccessMetric, help: "Whether the latest refresh completed without API errors."},
}

// Writes the latest telemetry and diagnostic metrics to ch.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, state := range c.devices {
		for _, spec := range specs {
			if value, ok := state.values[spec.name]; ok {
				ch <- prometheus.MustNewConstMetric(
					prometheus.NewDesc(spec.name, spec.help, []string{"device_serial"}, nil),
					prometheus.GaugeValue,
					value,
					state.device.SN,
				)
			}
		}
	}

	diagnostics := []float64{
		float64(len(c.devices)),
		float64(c.lastScrapeReports),
		float64(c.lastScrapeValues),
		boolGauge(c.lastScrapeSuccess),
	}
	for i, spec := range diagnosticSpecs {
		ch <- prometheus.MustNewConstMetric(
			prometheus.NewDesc(spec.name, spec.help, nil, nil),
			prometheus.GaugeValue,
			diagnostics[i],
		)
	}
}

// Sends the descriptors for all exported telemetry and diagnostic metrics to ch.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	for _, spec := range specs {
		ch <- prometheus.NewDesc(spec.name, spec.help, []string{"device_serial"}, nil)
	}
	for _, spec := range diagnosticSpecs {
		ch <- prometheus.NewDesc(spec.name, spec.help, nil, nil)
	}
}

func boolGauge(value bool) float64 {
	if value {
		return 1
	}
	return 0
}
