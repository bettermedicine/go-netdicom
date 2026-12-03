package netdicom

import (
	"testing"

	"github.com/bettermedicine/go-dicom"
	"github.com/bettermedicine/go-dicom/dicomuid"
	"github.com/bettermedicine/go-netdicom/pdu"
	"github.com/stretchr/testify/require"
)

func TestOnAssociateRequestIdentifiesImplementation(t *testing.T) {
	m := newContextManager("test")
	responses, err := m.onAssociateRequest([]pdu.SubItem{
		&pdu.ApplicationContextItem{Name: pdu.DICOMApplicationContextItemName},
		&pdu.PresentationContextItem{
			Type:      pdu.ItemTypePresentationContextRequest,
			ContextID: 1,
			Items: []pdu.SubItem{
				&pdu.AbstractSyntaxSubItem{Name: "1.2.840.10008.5.1.4.1.1.2"},
				&pdu.TransferSyntaxSubItem{Name: dicomuid.ExplicitVRLittleEndian},
			},
		},
		&pdu.UserInformationItem{Items: []pdu.SubItem{
			&pdu.UserInformationMaximumLengthItem{MaximumLengthReceived: 16384},
		}},
	})
	require.NoError(t, err)

	var userInformation *pdu.UserInformationItem
	for _, item := range responses {
		if ui, ok := item.(*pdu.UserInformationItem); ok {
			userInformation = ui
		}
	}
	require.NotNil(t, userInformation, "A-ASSOCIATE-AC has no user information item")

	var maxLength, classUID, versionName bool
	for _, item := range userInformation.Items {
		switch c := item.(type) {
		case *pdu.UserInformationMaximumLengthItem:
			maxLength = c.MaximumLengthReceived == uint32(DefaultMaxPDUSize)
		case *pdu.ImplementationClassUIDSubItem:
			classUID = c.Name == dicom.GoDICOMImplementationClassUID
		case *pdu.ImplementationVersionNameSubItem:
			versionName = c.Name == dicom.GoDICOMImplementationVersionName
		}
	}
	require.True(t, maxLength, "maximum length")
	require.True(t, classUID, "implementation class UID")
	require.True(t, versionName, "implementation version name")
}
