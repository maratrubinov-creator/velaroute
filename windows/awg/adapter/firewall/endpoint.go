// VelaRoute Windows adapter based on amneziawg-windows e90531d (MIT).
package firewall

import (
 "encoding/binary"
 "net"
 "runtime"
 "unsafe"
)

// Dynamic session, outbound TCP only. Keep both standard DNS ports closed.
func permitEndpointTCP(session uintptr, base *baseObjects, ip net.IP) error {
	display, err := createWtFwpmDisplayData0("VelaRoute endpoint TCP", "")
	if err != nil {
		return wrapErr(err)
	}
	var v6 wtFwpByteArray16
	layer := cFWPM_LAYER_ALE_AUTH_CONNECT_V4
	var addr wtFwpConditionValue0
	if v4 := ip.To4(); v4 != nil {
		addr = wtFwpConditionValue0{_type: cFWP_UINT32, value: uintptr(binary.BigEndian.Uint32(v4))}
	} else {
		layer = cFWPM_LAYER_ALE_AUTH_CONNECT_V6
		copy(v6.byteArray16[:], ip.To16())
		addr = wtFwpConditionValue0{_type: cFWP_BYTE_ARRAY16_TYPE, value: uintptr(unsafe.Pointer(&v6))}
	}
	conditions := []wtFwpmFilterCondition0{
		{fieldKey: cFWPM_CONDITION_IP_REMOTE_ADDRESS, matchType: cFWP_MATCH_EQUAL, conditionValue: addr},
		{fieldKey: cFWPM_CONDITION_IP_PROTOCOL, matchType: cFWP_MATCH_EQUAL,
			conditionValue: wtFwpConditionValue0{_type: cFWP_UINT8, value: uintptr(cIPPROTO_TCP)}},
		{fieldKey: cFWPM_CONDITION_IP_REMOTE_PORT, matchType: cFWP_MATCH_EQUAL,
			conditionValue: wtFwpConditionValue0{_type: cFWP_UINT16}},
	}
	f := wtFwpmFilter0{
		displayData: *display, providerKey: &base.provider, subLayerKey: base.filters,
		layerKey: layer, weight: filterWeight(11), numFilterConditions: 3,
		filterCondition: &conditions[0], action: wtFwpmAction0{_type: cFWP_ACTION_BLOCK},
	}
	var id uint64
	for _, port := range []uintptr{53, 853} {
		conditions[2].conditionValue.value = port
		if err := fwpmFilterAdd0(session, &f, 0, &id); err != nil {
			return wrapErr(err)
		}
	}
	f.weight = filterWeight(10)
	f.numFilterConditions = 2
	f.action._type = cFWP_ACTION_PERMIT
	err = fwpmFilterAdd0(session, &f, 0, &id)
	runtime.KeepAlive(&v6)
	return err
}
