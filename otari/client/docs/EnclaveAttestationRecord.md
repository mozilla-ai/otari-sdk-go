# EnclaveAttestationRecord

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfigRepo** | **string** | The repository whose code the measurement was checked against. | 
**Host** | **string** | The enclave&#39;s host. | 
**HpkePublicKey** | **string** | The key the enclave holds for clients to encrypt requests to. | 
**Measurement** | **string** | The enclave&#39;s measurement, which matched the code&#39;s. | 
**MeasurementType** | **string** | Tinfoil&#39;s predicate type for the hardware report, naming the platform (AMD SEV-SNP or Intel TDX). | 
**ReleaseDigest** | **string** | The digest of the release Sigstore attests the code repository built, searchable on Sigstore. | 
**ReleaseTag** | Pointer to **NullableString** |  | [optional] 
**TlsPublicKey** | **string** | SHA-256 of the enclave&#39;s TLS public key, which the attestation binds and the connection presented. | 
**VerifiedAt** | **string** | When Otari verified the attestation (ISO 8601, UTC). | 
**Verifier** | **string** | The software that verified it, and its version. | 

## Methods

### NewEnclaveAttestationRecord

`func NewEnclaveAttestationRecord(configRepo string, host string, hpkePublicKey string, measurement string, measurementType string, releaseDigest string, tlsPublicKey string, verifiedAt string, verifier string, ) *EnclaveAttestationRecord`

NewEnclaveAttestationRecord instantiates a new EnclaveAttestationRecord object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnclaveAttestationRecordWithDefaults

`func NewEnclaveAttestationRecordWithDefaults() *EnclaveAttestationRecord`

NewEnclaveAttestationRecordWithDefaults instantiates a new EnclaveAttestationRecord object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfigRepo

`func (o *EnclaveAttestationRecord) GetConfigRepo() string`

GetConfigRepo returns the ConfigRepo field if non-nil, zero value otherwise.

### GetConfigRepoOk

`func (o *EnclaveAttestationRecord) GetConfigRepoOk() (*string, bool)`

GetConfigRepoOk returns a tuple with the ConfigRepo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigRepo

`func (o *EnclaveAttestationRecord) SetConfigRepo(v string)`

SetConfigRepo sets ConfigRepo field to given value.


### GetHost

`func (o *EnclaveAttestationRecord) GetHost() string`

GetHost returns the Host field if non-nil, zero value otherwise.

### GetHostOk

`func (o *EnclaveAttestationRecord) GetHostOk() (*string, bool)`

GetHostOk returns a tuple with the Host field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHost

`func (o *EnclaveAttestationRecord) SetHost(v string)`

SetHost sets Host field to given value.


### GetHpkePublicKey

`func (o *EnclaveAttestationRecord) GetHpkePublicKey() string`

GetHpkePublicKey returns the HpkePublicKey field if non-nil, zero value otherwise.

### GetHpkePublicKeyOk

`func (o *EnclaveAttestationRecord) GetHpkePublicKeyOk() (*string, bool)`

GetHpkePublicKeyOk returns a tuple with the HpkePublicKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHpkePublicKey

`func (o *EnclaveAttestationRecord) SetHpkePublicKey(v string)`

SetHpkePublicKey sets HpkePublicKey field to given value.


### GetMeasurement

`func (o *EnclaveAttestationRecord) GetMeasurement() string`

GetMeasurement returns the Measurement field if non-nil, zero value otherwise.

### GetMeasurementOk

`func (o *EnclaveAttestationRecord) GetMeasurementOk() (*string, bool)`

GetMeasurementOk returns a tuple with the Measurement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasurement

`func (o *EnclaveAttestationRecord) SetMeasurement(v string)`

SetMeasurement sets Measurement field to given value.


### GetMeasurementType

`func (o *EnclaveAttestationRecord) GetMeasurementType() string`

GetMeasurementType returns the MeasurementType field if non-nil, zero value otherwise.

### GetMeasurementTypeOk

`func (o *EnclaveAttestationRecord) GetMeasurementTypeOk() (*string, bool)`

GetMeasurementTypeOk returns a tuple with the MeasurementType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasurementType

`func (o *EnclaveAttestationRecord) SetMeasurementType(v string)`

SetMeasurementType sets MeasurementType field to given value.


### GetReleaseDigest

`func (o *EnclaveAttestationRecord) GetReleaseDigest() string`

GetReleaseDigest returns the ReleaseDigest field if non-nil, zero value otherwise.

### GetReleaseDigestOk

`func (o *EnclaveAttestationRecord) GetReleaseDigestOk() (*string, bool)`

GetReleaseDigestOk returns a tuple with the ReleaseDigest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReleaseDigest

`func (o *EnclaveAttestationRecord) SetReleaseDigest(v string)`

SetReleaseDigest sets ReleaseDigest field to given value.


### GetReleaseTag

`func (o *EnclaveAttestationRecord) GetReleaseTag() string`

GetReleaseTag returns the ReleaseTag field if non-nil, zero value otherwise.

### GetReleaseTagOk

`func (o *EnclaveAttestationRecord) GetReleaseTagOk() (*string, bool)`

GetReleaseTagOk returns a tuple with the ReleaseTag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReleaseTag

`func (o *EnclaveAttestationRecord) SetReleaseTag(v string)`

SetReleaseTag sets ReleaseTag field to given value.

### HasReleaseTag

`func (o *EnclaveAttestationRecord) HasReleaseTag() bool`

HasReleaseTag returns a boolean if a field has been set.

### SetReleaseTagNil

`func (o *EnclaveAttestationRecord) SetReleaseTagNil(b bool)`

 SetReleaseTagNil sets the value for ReleaseTag to be an explicit nil

### UnsetReleaseTag
`func (o *EnclaveAttestationRecord) UnsetReleaseTag()`

UnsetReleaseTag ensures that no value is present for ReleaseTag, not even an explicit nil
### GetTlsPublicKey

`func (o *EnclaveAttestationRecord) GetTlsPublicKey() string`

GetTlsPublicKey returns the TlsPublicKey field if non-nil, zero value otherwise.

### GetTlsPublicKeyOk

`func (o *EnclaveAttestationRecord) GetTlsPublicKeyOk() (*string, bool)`

GetTlsPublicKeyOk returns a tuple with the TlsPublicKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTlsPublicKey

`func (o *EnclaveAttestationRecord) SetTlsPublicKey(v string)`

SetTlsPublicKey sets TlsPublicKey field to given value.


### GetVerifiedAt

`func (o *EnclaveAttestationRecord) GetVerifiedAt() string`

GetVerifiedAt returns the VerifiedAt field if non-nil, zero value otherwise.

### GetVerifiedAtOk

`func (o *EnclaveAttestationRecord) GetVerifiedAtOk() (*string, bool)`

GetVerifiedAtOk returns a tuple with the VerifiedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifiedAt

`func (o *EnclaveAttestationRecord) SetVerifiedAt(v string)`

SetVerifiedAt sets VerifiedAt field to given value.


### GetVerifier

`func (o *EnclaveAttestationRecord) GetVerifier() string`

GetVerifier returns the Verifier field if non-nil, zero value otherwise.

### GetVerifierOk

`func (o *EnclaveAttestationRecord) GetVerifierOk() (*string, bool)`

GetVerifierOk returns a tuple with the Verifier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifier

`func (o *EnclaveAttestationRecord) SetVerifier(v string)`

SetVerifier sets Verifier field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


