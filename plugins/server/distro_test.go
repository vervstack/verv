package server

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_ParseDistro_Scenarios(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		content  string
		wantType any
		wantErr  error
	}{
		{
			name:     "ubuntu unquoted",
			content:  "NAME=Ubuntu\nID=ubuntu\nVERSION_CODENAME=jammy\n",
			wantType: &ubuntuDistro{},
			wantErr:  nil,
		},
		{
			name:     "ubuntu quoted uppercase",
			content:  "ID=\"UBUNTU\"\n",
			wantType: &ubuntuDistro{},
			wantErr:  nil,
		},
		{
			name:     "alpine linux",
			content:  "NAME=\"Alpine Linux\"\nID=alpine\nVERSION_ID=3.20.0\n",
			wantType: &alpineDistro{},
			wantErr:  nil,
		},
		{
			name:     "debian unsupported",
			content:  "ID=debian\n",
			wantType: nil,
			wantErr:  errUnsupportedOs,
		},
		{
			name:     "centos unsupported",
			content:  "ID=\"centos\"\n",
			wantType: nil,
			wantErr:  errUnsupportedOs,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			distro, err := parseDistro(tc.content)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				require.Nil(t, distro)

				return
			}

			require.NoError(t, err)
			require.NotNil(t, distro)
			require.IsType(t, tc.wantType, distro)
		})
	}
}

func Test_AlpineDistro_SudoGroupName(t *testing.T) {
	t.Parallel()

	d := newAlpineDistro()
	require.Equal(t, "wheel", d.SudoGroupName())

	u := newUbuntuDistro()
	require.Equal(t, "sudo", u.SudoGroupName())
}

func Test_AlpineDistro_SysboxReturnsSkipError(t *testing.T) {
	t.Parallel()

	d := newAlpineDistro()

	msg, err := d.InstallSysbox(context.Background(), Options{})
	require.Empty(t, msg)
	require.Error(t, err)

	var skip *skipError

	require.ErrorAs(t, err, &skip)
	require.Equal(t, "sysbox unsupported on alpine", skip.reason)
}

func Test_InstallSysbox_AlpineOptionSkips(t *testing.T) {
	t.Parallel()

	opts := Options{
		Distro: newAlpineDistro(),
	}

	msg, err := installSysbox(context.Background(), opts)
	require.Empty(t, msg)
	require.Error(t, err)

	var skip *skipError

	require.ErrorAs(t, err, &skip)
	require.Equal(t, "sysbox unsupported on alpine", skip.reason)
}

func Test_AlpineDistro_CheckBasePackagesCommand(t *testing.T) {
	t.Parallel()

	// Verify alpineBasePackages definition
	expected := []string{
		alpineBasePackages[0],
		alpineBasePackages[1],
		caCertificatesPackage,
		alpineBasePackages[3],
	}
	require.Equal(t, expected, alpineBasePackages)
}

func Test_AlpineDistro_Vim(t *testing.T) {
	t.Parallel()

	d := newAlpineDistro()
	opts := Options{Distro: d}

	// In test environment without apk or vim installed, IsVimSetUp returns false
	require.False(t, d.IsVimSetUp(context.Background(), opts))
	require.False(t, isVimSetUp(context.Background(), opts))
}
